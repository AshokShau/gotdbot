package gotdbot

func (m *InlineMessageId) messageID() (string, error) {
	if m == nil || m.Id == "" {
		return "", ErrUpdateHasNoMessage
	}
	return m.Id, nil
}

// EditText replaces the inline message's formatted text.
func (m *InlineMessageId) EditText(c *Client, text string, opts *EditMessageTextOpts) error {
	id, err := m.messageID()
	if err != nil {
		return err
	}
	return c.EditInlineText(id, text, opts)
}

// EditCaption replaces or removes the inline message's caption.
func (m *InlineMessageId) EditCaption(c *Client, caption string, opts *EditMessageCaptionOpts) error {
	id, err := m.messageID()
	if err != nil {
		return err
	}
	return c.EditInlineCaption(id, caption, opts)
}

// EditReplyMarkup replaces or removes the inline message's keyboard.
func (m *InlineMessageId) EditReplyMarkup(c *Client, opts *EditInlineMessageReplyMarkupOpts) error {
	id, err := m.messageID()
	if err != nil {
		return err
	}
	return c.EditInlineMessageReplyMarkup(id, opts)
}

// EditContent replaces the inline message's editable content.
func (m *InlineMessageId) EditContent(c *Client, content InputMessageContent, opts *EditInlineMessageMediaOpts) error {
	id, err := m.messageID()
	if err != nil {
		return err
	}
	return c.EditInlineContent(id, content, opts)
}

// EditMedia replaces the inline message's media. New files cannot be uploaded.
func (m *InlineMessageId) EditMedia(c *Client, content InputMessageContent, opts *EditInlineMessageMediaOpts) error {
	id, err := m.messageID()
	if err != nil {
		return err
	}
	return c.EditInlineMessageMedia(id, content, opts)
}

// EditPhoto replaces the inline message's photo and caption.
func (m *InlineMessageId) EditPhoto(c *Client, photo InputFile, opts *EditMessagePhotoOpts) error {
	id, err := m.messageID()
	if err != nil {
		return err
	}
	return c.EditInlineMessagePhoto(id, photo, opts)
}

// EditVideo replaces the inline message's video and caption.
func (m *InlineMessageId) EditVideo(c *Client, video InputFile, opts *EditMessageVideoOpts) error {
	id, err := m.messageID()
	if err != nil {
		return err
	}
	return c.EditInlineMessageVideo(id, video, opts)
}

// EditAnimation replaces the inline message's animation and caption.
func (m *InlineMessageId) EditAnimation(c *Client, animation InputFile, opts *EditMessageAnimationOpts) error {
	id, err := m.messageID()
	if err != nil {
		return err
	}
	return c.EditInlineMessageAnimation(id, animation, opts)
}

// EditAudio replaces the inline message's audio and caption.
func (m *InlineMessageId) EditAudio(c *Client, audio InputFile, opts *EditMessageAudioOpts) error {
	id, err := m.messageID()
	if err != nil {
		return err
	}
	return c.EditInlineMessageAudio(id, audio, opts)
}

// EditDocument replaces the inline message's document and caption.
func (m *InlineMessageId) EditDocument(c *Client, document InputFile, opts *EditMessageDocumentOpts) error {
	id, err := m.messageID()
	if err != nil {
		return err
	}
	return c.EditInlineMessageDocument(id, document, opts)
}

// EditRichMessage replaces the inline message with rich content.
func (m *InlineMessageId) EditRichMessage(c *Client, message *InputRichMessage, opts *EditRichMessageOpts) error {
	id, err := m.messageID()
	if err != nil {
		return err
	}
	return c.EditInlineRichMessage(id, message, opts)
}

// EditRichMessageMarkdown replaces the inline message with rich Markdown.
func (m *InlineMessageId) EditRichMessageMarkdown(c *Client, text string, opts *EditRichTextOpts) error {
	id, err := m.messageID()
	if err != nil {
		return err
	}
	return c.EditInlineRichMessageMarkdown(id, text, opts)
}

// EditRichMessageHTML replaces the inline message with rich HTML.
func (m *InlineMessageId) EditRichMessageHTML(c *Client, text string, opts *EditRichTextOpts) error {
	id, err := m.messageID()
	if err != nil {
		return err
	}
	return c.EditInlineRichMessageHTML(id, text, opts)
}
