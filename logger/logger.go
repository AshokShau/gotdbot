// Package logger provides the structured logger used by gotdbot.
package logger

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	colorReset   = "\033[0m"
	colorRed     = "\033[0;31m"
	colorBoldRed = "\033[1;31m"
	colorGreen   = "\033[0;32m"
	colorYellow  = "\033[0;33m"
	colorPurple  = "\033[0;35m"
	colorCyan    = "\033[0;36m"
	colorGray    = "\033[0;90m"
	colorWhite   = "\033[0;37m"
)

// Logger writes structured records through slog and supports printf-style helpers.
type Logger struct {
	sl *slog.Logger
}

// Option configures a Logger created by New.
type Option func(*config)

type config struct {
	level   slog.Level
	out     io.Writer
	handler slog.Handler
	color   *bool
}

// WithLevel sets the minimum log level for the built-in handler.
func WithLevel(l slog.Level) Option {
	return func(c *config) { c.level = l }
}

// WithOutput sends built-in handler output to w.
func WithOutput(w io.Writer) Option {
	return func(c *config) { c.out = w }
}

// WithHandler supplies a custom slog.Handler, overriding level/output.
func WithHandler(h slog.Handler) Option {
	return func(c *config) { c.handler = h }
}

// WithNoColor explicitly disables (true) or enables (false) ANSI colors.
// By default colors are enabled only when the output is a terminal.
func WithNoColor(noColor bool) Option {
	enabled := !noColor
	return func(c *config) { c.color = &enabled }
}

// New builds a Logger from options. With no options it logs INFO+ to stderr.
func New(opts ...Option) *Logger {
	c := &config{level: slog.LevelInfo, out: os.Stderr}
	for _, o := range opts {
		o(c)
	}
	h := c.handler
	if h == nil {
		color := shouldUseColor(c.out, c.color)
		h = &plainHandler{
			level: c.level,
			out:   c.out,
			color: color,
			mu:    &sync.Mutex{},
		}
	}
	return &Logger{sl: slog.New(h)}
}

// From wraps an existing *slog.Logger; a nil sl yields a disabled logger.
func From(sl *slog.Logger) *Logger {
	if sl == nil {
		return Disabled()
	}
	return &Logger{sl: sl}
}

// Disabled returns a logger that discards everything.
func Disabled() *Logger {
	h := slog.NewTextHandler(io.Discard, &slog.HandlerOptions{Level: slog.LevelError + 1})
	return &Logger{sl: slog.New(h)}
}

// With returns a child logger that attaches the given attrs to every record.
func (l *Logger) With(args ...any) *Logger {
	if l == nil || l.sl == nil {
		return Disabled()
	}
	return &Logger{sl: l.sl.With(args...)}
}

func (l *Logger) Debug(msg string, args ...any) { l.log(slog.LevelDebug, msg, args...) }
func (l *Logger) Info(msg string, args ...any)  { l.log(slog.LevelInfo, msg, args...) }
func (l *Logger) Warn(msg string, args ...any)  { l.log(slog.LevelWarn, msg, args...) }
func (l *Logger) Error(msg string, args ...any) { l.log(slog.LevelError, msg, args...) }

func (l *Logger) Debugf(format string, args ...any) { l.logf(slog.LevelDebug, format, args...) }
func (l *Logger) Infof(format string, args ...any)  { l.logf(slog.LevelInfo, format, args...) }
func (l *Logger) Warnf(format string, args ...any)  { l.logf(slog.LevelWarn, format, args...) }
func (l *Logger) Errorf(format string, args ...any) { l.logf(slog.LevelError, format, args...) }

func (l *Logger) log(level slog.Level, msg string, args ...any) {
	if l == nil || l.sl == nil || !l.sl.Enabled(context.Background(), level) {
		return
	}
	var pcs [1]uintptr
	runtime.Callers(3, pcs[:])
	r := slog.NewRecord(time.Now(), level, msg, pcs[0])
	r.Add(args...)
	_ = l.sl.Handler().Handle(context.Background(), r)
}

func (l *Logger) logf(level slog.Level, format string, args ...any) {
	if l == nil || l.sl == nil || !l.sl.Enabled(context.Background(), level) {
		return
	}
	var pcs [1]uintptr
	runtime.Callers(3, pcs[:])
	r := slog.NewRecord(time.Now(), level, fmt.Sprintf(format, args...), pcs[0])
	_ = l.sl.Handler().Handle(context.Background(), r)
}

type plainHandler struct {
	level slog.Level
	out   io.Writer
	color bool
	mu    *sync.Mutex
	attrs []slog.Attr
	group string
}

func (h *plainHandler) Enabled(_ context.Context, level slog.Level) bool {
	return level >= h.level
}

func (h *plainHandler) Handle(_ context.Context, r slog.Record) error {
	var b strings.Builder
	b.Grow(128)

	h.writeColored(&b, colorGray, r.Time.Format("15:04:05.000"))
	b.WriteByte(' ')

	lvlColor, lvlText := levelStyle(r.Level)
	h.writeColored(&b, lvlColor, lvlText)
	b.WriteByte(' ')

	if h.group != "" {
		h.writeColored(&b, colorCyan, "["+h.group+"]")
		b.WriteByte(' ')
	}

	if r.PC != 0 {
		fs := runtime.CallersFrames([]uintptr{r.PC})
		f, _ := fs.Next()
		if loc := shortFile(f.File, f.Function); loc != "" {
			loc += ":" + strconv.Itoa(f.Line)
			h.writeColored(&b, colorWhite, loc)
			b.WriteByte(' ')
		}
	}

	b.WriteString(r.Message)

	for _, a := range h.attrs {
		h.writeAttr(&b, a)
	}
	r.Attrs(func(a slog.Attr) bool {
		h.writeAttr(&b, a)
		return true
	})

	b.WriteByte('\n')

	h.mu.Lock()
	defer h.mu.Unlock()
	_, err := io.WriteString(h.out, b.String())
	return err
}

func (h *plainHandler) writeColored(b *strings.Builder, color, s string) {
	if !h.color {
		b.WriteString(s)
		return
	}
	b.WriteString(color)
	b.WriteString(s)
	b.WriteString(colorReset)
}

func (h *plainHandler) writeAttr(b *strings.Builder, a slog.Attr) {
	a.Value = a.Value.Resolve()
	if a.Equal(slog.Attr{}) {
		return
	}
	b.WriteByte(' ')
	h.writeColored(b, colorCyan, a.Key)
	b.WriteByte('=')
	fmt.Fprint(b, a.Value.Any())
}

func (h *plainHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	newHandler := *h
	newHandler.attrs = make([]slog.Attr, len(h.attrs)+len(attrs))
	copy(newHandler.attrs, h.attrs)
	copy(newHandler.attrs[len(h.attrs):], attrs)
	return &newHandler
}

func (h *plainHandler) WithGroup(name string) slog.Handler {
	if name == "" {
		return h
	}
	newHandler := *h
	if newHandler.group != "" {
		newHandler.group += "." + name
	} else {
		newHandler.group = name
	}
	return &newHandler
}

// shortFile returns dir/file (stripping Go module @version suffixes), or just file for package main or root paths.
func shortFile(file, fn string) string {
	if file == "" {
		return ""
	}
	base := filepath.Base(file)
	if strings.HasPrefix(fn, "main.") {
		return base
	}
	dir := filepath.Base(filepath.Dir(file))
	if i := strings.IndexByte(dir, '@'); i > 0 {
		dir = dir[:i]
	}
	if dir == "." || dir == string(filepath.Separator) || dir == "" {
		return base
	}
	return dir + "/" + base
}

func levelStyle(level slog.Level) (color, text string) {
	switch {
	case level < slog.LevelInfo:
		return colorPurple, "DEBUG"
	case level < slog.LevelWarn:
		return colorGreen, "INFO "
	case level < slog.LevelError:
		return colorYellow, "WARN "
	case level == slog.LevelError:
		return colorRed, "ERROR"
	default:
		return colorBoldRed, level.String()
	}
}

func shouldUseColor(w io.Writer, explicit *bool) bool {
	if explicit != nil {
		return *explicit
	}
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	info, err := f.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}
