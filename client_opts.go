package gotdbot

import (
	"log/slog"
	"os"
	"runtime"
	"time"

	"github.com/AshokShau/gotdbot/logger"
)

// AutoRetry controls missing-object lookups and the maximum automatic flood wait.
type AutoRetry struct {
	// ChatNotFound retries a request after loading a chat rejected as missing.
	ChatNotFound bool
	// MessageNotFound retries a request after loading a message rejected as missing.
	MessageNotFound bool
	// MaxFloodWait allows one flood retry within this delay; zero disables it.
	MaxFloodWait time.Duration
}

// ClientOpts configures account storage, authentication, logging, and update handling.
// Use DefaultClientConfig as a starting point when changing only a few fields.
// In a struct literal, the three database booleans use Go's false zero value.
type ClientOpts struct {
	// PanicHandler receives panics from user update handlers.
	PanicHandler func(client *Client, update TlObject, r any)
	// ErrorHandler receives errors returned by user update handlers.
	ErrorHandler func(client *Client, update TlObject, err error) error

	// LibraryPath is the TDLib shared library to load; empty uses the library's lookup behavior.
	LibraryPath string
	// UseTestDC selects Telegram's test data center.
	UseTestDC bool
	// DatabaseDirectory stores this account's TDLib database.
	DatabaseDirectory string
	// FilesDirectory stores files downloaded by TDLib.
	FilesDirectory string
	// DatabaseEncryptionKey protects the local TDLib database.
	DatabaseEncryptionKey string
	// UseFileDatabase stores information about files across restarts. It is true in DefaultClientConfig.
	UseFileDatabase bool
	// UseChatInfoDatabase stores chat and user information across restarts. It is true in DefaultClientConfig.
	UseChatInfoDatabase bool
	// UseMessageDatabase keeps a local cache of chats and messages across restarts.
	// It is false in DefaultClientConfig. TDLib requires it for searchChatMessages;
	// enabling it also implies UseChatInfoDatabase in TDLib. When disabled, TDLib
	// drops its local message database during initialization.
	UseMessageDatabase bool
	// UseSecretChats enables secret chats for user accounts.
	UseSecretChats bool
	// LoadMessagesBeforeReply fetches the replied-to message when TDLib lacks it locally.
	LoadMessagesBeforeReply bool
	// SystemLanguageCode, DeviceModel, SystemVersion, and ApplicationVersion identify this client to TDLib.
	SystemLanguageCode string
	DeviceModel        string
	SystemVersion      string
	ApplicationVersion string
	// TDLibOptions are applied during authorization before setting TDLib parameters.
	TDLibOptions *TDLibOptions
	// Logger receives library diagnostics; nil uses the default logger.
	Logger *logger.Logger
	// QrMode uses QR code authentication for user accounts instead of asking for a phone number.
	QrMode bool
	// AuthorizationTimeout bounds how long Start waits for authorization.
	AuthorizationTimeout time.Duration
	// RequestTimeout limits requests and send completion; nonpositive disables it.
	RequestTimeout time.Duration
	// UpdateWorkers bounds concurrent user handlers; default 2. Use 1 for order.
	UpdateWorkers int
	// UpdateQueueSize sets the initial queue buffer; default 1000. The queue
	// grows in memory when full, without blocking the shared receiver.
	UpdateQueueSize int
	// ReceiveOldMessages disables historical-message filtering for bots.
	ReceiveOldMessages bool
	// DropPendingUpdates skips startup updates until auth and connection are ready.
	DropPendingUpdates bool
	// LogVerbosityLevel is retained for compatibility; use Client.SetLogVerbosityLevel
	// to change TDLib logging. This option is not applied during startup.
	LogVerbosityLevel int32
	// LogStream is retained for compatibility; use Client.SetLogStream to change
	// TDLib logging. This option is not applied during startup.
	LogStream LogStream
	// AutoRetry controls selected missing-object and flood-wait retries.
	AutoRetry *AutoRetry
	// ParseMode is used by text helpers when their own parse mode is empty.
	ParseMode string
}

// DefaultClientConfig returns a fresh configuration with the file and chat-info
// databases enabled and the message database disabled. Modify the returned value
// to change a few settings without losing these defaults.
func DefaultClientConfig() *ClientOpts {
	return &ClientOpts{
		DatabaseDirectory:       "database",
		FilesDirectory:          "",
		DatabaseEncryptionKey:   "",
		UseFileDatabase:         true,
		UseChatInfoDatabase:     true,
		UseMessageDatabase:      false,
		UseSecretChats:          false,
		LoadMessagesBeforeReply: false,
		SystemLanguageCode:      "en",
		DeviceModel:             "Gotdbot",
		SystemVersion:           runtime.GOOS,
		ApplicationVersion:      "Gotdbot " + Version,
		Logger:                  logger.New(logger.WithLevel(slog.LevelInfo), logger.WithOutput(os.Stdout)),
		QrMode:                  false,
		AuthorizationTimeout:    60 * time.Second,
		UpdateWorkers:           2,
		UpdateQueueSize:         1000,
		LogVerbosityLevel:       2,
		AutoRetry:               &AutoRetry{},
		ParseMode:               "",
	}
}
