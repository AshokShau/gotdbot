package gotdbot

import (
	"time"
)

// WaitMessageOpts controls which new message Ask returns and when it stops waiting.
type WaitMessageOpts struct {
	// Filter accepts messages to return. Nil accepts any message in the chat.
	Filter func(*Message) bool
	// CancellationFilter causes Ask to return ConversationCancelled when it matches.
	CancellationFilter func(*Message) bool
	// Timeout defaults to one minute when nonpositive.
	Timeout time.Duration
}

// Ask waits for a new message in the specified chat.
func (c *Client) Ask(chatId int64, opts *WaitMessageOpts) (*Message, error) {
	if opts == nil {
		opts = &WaitMessageOpts{}
	}

	filter := opts.Filter
	cancellationFilter := opts.CancellationFilter
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = time.Minute
	}

	msgFilter := func(client *Client, update TlObject) bool {
		u, ok := update.(*UpdateNewMessage)
		if !ok || u == nil || u.Message == nil {
			return false
		}

		msg := u.Message
		if msg.ChatId != chatId {
			return false
		}

		if cancellationFilter != nil && cancellationFilter(msg) {
			return true
		}

		if filter != nil && !filter(msg) {
			return false
		}
		return true
	}

	u, err := c.WaitForChat(chatId, msgFilter, timeout)
	if err != nil {
		return nil, err
	}

	msg := u.(*UpdateNewMessage).Message
	if cancellationFilter != nil && cancellationFilter(msg) {
		return nil, ConversationCancelled
	}

	return msg, nil
}
