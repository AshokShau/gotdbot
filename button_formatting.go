package gotdbot

import (
	"fmt"
	"strings"
)

func readButtonMarkdownLink(text string, start int) (string, string, int, bool) {
	depth, middle := 1, -1
	for pos := start + 1; pos < len(text); pos++ {
		switch text[pos] {
		case '\\':
			pos++
		case '[':
			depth++
		case ']':
			depth--
			if depth == 0 {
				middle = pos
			}
		}
		if middle >= 0 {
			break
		}
	}
	if middle < 0 || middle+1 >= len(text) || text[middle+1] != '(' {
		return "", "", 0, false
	}
	depth = 1
	for pos := middle + 2; pos < len(text); pos++ {
		switch text[pos] {
		case '\\':
			pos++
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return text[start+1 : middle], text[middle+2 : pos], pos + 1, true
			}
		}
	}
	return "", "", 0, false
}

func unescapeButtonMarkdown(text string) string {
	var out strings.Builder
	for pos := 0; pos < len(text); pos++ {
		if text[pos] == '\\' && pos+1 < len(text) && text[pos+1] >= '!' && text[pos+1] <= '~' {
			pos++
		}
		out.WriteByte(text[pos])
	}
	return out.String()
}

func buttonMarkdownCodeEnd(text string, start int) int {
	end := start
	for end < len(text) && text[end] == '`' {
		end++
	}
	delimiter := text[start:end]
	for pos := end; pos < len(text); pos++ {
		if text[pos] == '\\' {
			pos++
			continue
		}
		if strings.HasPrefix(text[pos:], delimiter) {
			return pos + len(delimiter)
		}
	}
	return len(text)
}

type buttonHTMLTag struct {
	name    string
	closing bool
	end     int
}

func readButtonHTMLTag(text string, start int) (buttonHTMLTag, bool) {
	var tag buttonHTMLTag
	pos := start + 1
	if pos < len(text) && text[pos] == '/' {
		tag.closing = true
		pos++
	}
	nameStart := pos
	for pos < len(text) && ((text[pos] >= 'a' && text[pos] <= 'z') || (text[pos] >= 'A' && text[pos] <= 'Z') || text[pos] == '-') {
		pos++
	}
	if pos == nameStart {
		return tag, false
	}
	tag.name = strings.ToLower(text[nameStart:pos])
	for pos < len(text) {
		for pos < len(text) && strings.ContainsRune(" \t\r\n/", rune(text[pos])) {
			pos++
		}
		if pos == len(text) {
			return tag, false
		}
		if text[pos] == '>' {
			tag.end = pos + 1
			return tag, true
		}
		attrStart := pos
		for pos < len(text) && !strings.ContainsRune(" \t\r\n=><", rune(text[pos])) {
			pos++
		}
		if attrStart == pos {
			return tag, false
		}
		for pos < len(text) && strings.ContainsRune(" \t\r\n", rune(text[pos])) {
			pos++
		}
		if pos < len(text) && text[pos] == '=' {
			pos++
			for pos < len(text) && strings.ContainsRune(" \t\r\n", rune(text[pos])) {
				pos++
			}
			if pos == len(text) {
				return tag, false
			}
			if text[pos] == '\'' || text[pos] == '"' {
				quote := text[pos]
				pos++
				for pos < len(text) && text[pos] != quote {
					pos++
				}
				if pos == len(text) {
					return tag, false
				}
				pos++
			} else {
				for pos < len(text) && !strings.ContainsRune(" \t\r\n><", rune(text[pos])) {
					pos++
				}
			}
		}
	}
	return tag, false
}

func buttonHTMLElementEnd(text string, tag buttonHTMLTag) int {
	depth := 1
	for pos := tag.end; pos < len(text); {
		index := strings.IndexByte(text[pos:], '<')
		if index < 0 {
			break
		}
		pos += index
		if next, ok := readButtonHTMLTag(text, pos); ok {
			if next.name == tag.name {
				if next.closing {
					depth--
				} else {
					depth++
				}
				if depth == 0 {
					return next.end
				}
			}
			pos = next.end
		} else {
			pos++
		}
	}
	return len(text)
}

// ParseButtonMarkup extracts [Name](buttonurl:...) buttons, preserving code and escaped links.
func ParseButtonMarkup(text, parseMode string) (string, *ReplyMarkupInlineKeyboard, error) {
	mode := strings.ToLower(parseMode)
	if mode != ParseModeNone && mode != ParseModeHTML && mode != ParseModeMarkdown && mode != ParseModeMarkdownV2 {
		return "", nil, fmt.Errorf("unsupported text parse mode %q", parseMode)
	}

	var out strings.Builder
	var rows [][]InlineKeyboardButton
	for pos := 0; pos < len(text); {
		end := pos + 1
		var name, target string
		var matched bool
		if mode == ParseModeHTML && text[pos] == '<' {
			if tag, ok := readButtonHTMLTag(text, pos); ok {
				end = tag.end
				if !tag.closing && (tag.name == "code" || tag.name == "pre" || tag.name == "a") {
					end = buttonHTMLElementEnd(text, tag)
				}
			}
		} else {
			switch text[pos] {
			case '\\':
				if end < len(text) {
					end++
					if mode == ParseModeNone && (text[pos+1] == '\\' || text[pos+1] == '[') {
						out.WriteString(text[pos+1 : end])
						pos = end
						continue
					}
				}
			case '`':
				if mode == ParseModeMarkdown || mode == ParseModeMarkdownV2 {
					end = buttonMarkdownCodeEnd(text, pos)
				}
			case '[':
				if label, destination, linkEnd, ok := readButtonMarkdownLink(text, pos); ok {
					end = linkEnd
					image := pos > 0 && text[pos-1] == '!'
					if image {
						for before := pos - 2; before >= 0 && text[before] == '\\'; before-- {
							image = !image
						}
					}
					if !image && isButtonTarget(destination) {
						name, target, matched = unescapeButtonMarkdown(label), destination, true
					}
				}
			}
		}
		if matched {
			button, same, err := parseInlineButton(name, target)
			if err != nil {
				return "", nil, err
			}
			if same && len(rows) > 0 {
				rows[len(rows)-1] = append(rows[len(rows)-1], button)
			} else {
				rows = append(rows, []InlineKeyboardButton{button})
			}
		} else {
			out.WriteString(text[pos:end])
		}
		pos = end
	}
	if len(rows) == 0 {
		return out.String(), nil, nil
	}
	return strings.TrimSpace(out.String()), &ReplyMarkupInlineKeyboard{Rows: rows}, nil
}

// ParseTextWithButtons parses ordinary text and returns its inline keyboard.
func (c *Client) ParseTextWithButtons(text, parseMode string) (*FormattedText, *ReplyMarkupInlineKeyboard, error) {
	body, keyboard, err := ParseButtonMarkup(text, parseMode)
	if err != nil {
		return nil, nil, err
	}
	formatted, err := c.ParseText(body, parseMode)
	if err != nil {
		return nil, nil, err
	}
	return formatted, keyboard, nil
}

// Format renders an inline keyboard using the same button syntax in every text mode.
func (k *ReplyMarkupInlineKeyboard) Format() (string, error) {
	if k == nil {
		return "", nil
	}
	var out strings.Builder
	for _, row := range k.Rows {
		for column, button := range row {
			target, err := inlineButtonTarget(button)
			if err != nil {
				return "", err
			}
			if column > 0 {
				target += ":same"
			}
			if out.Len() > 0 {
				out.WriteByte('\n')
			}
			label := strings.NewReplacer("\\", "\\\\", "[", "\\[", "]", "\\]").Replace(button.Text)
			out.WriteString("[" + label + "](" + target + ")")
		}
	}
	return out.String(), nil
}
