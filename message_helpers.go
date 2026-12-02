package gotdbot

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Content and identity

// IsPrivate checks if the message is from a private chat (user).
func (m *Message) IsPrivate() bool {
	return m != nil && m.ChatId > 0 && m.ChatId < 1<<40
}

// IsGroup checks if the message is from a basic group, excluding supergroups.
func (m *Message) IsGroup() bool {
	return m != nil && m.ChatId < 0 && m.ChatId > supergroupChatIDOffset
}

// IsSupergroup checks if the message is from a supergroup, excluding channels.
func (m *Message) IsSupergroup() bool {
	return m != nil && isSupergroupOrChannelID(m.ChatId) && !m.IsChannelPost
}

// IsSecret checks if the message is from a secret chat.
func (m *Message) IsSecret() bool {
	return m != nil && m.ChatId >= minSecretChatID && m.ChatId <= maxSecretChatID && m.ChatId != secretChatIDOffset
}

// IsOutgoingMessage returns true if the message is outgoing.
func (m *Message) IsOutgoingMessage() bool {
	return m != nil && m.IsOutgoing
}

// IsEditedMessage returns true if the message is edited.
func (m *Message) IsEditedMessage() bool {
	return m != nil && m.EditDate > 0
}

// IsChannel checks if the message is from a channel.
func (m *Message) IsChannel() bool {
	return m != nil && isSupergroupOrChannelID(m.ChatId) && m.IsChannelPost
}

func isSupergroupOrChannelID(id int64) bool {
	return (id < supergroupChatIDOffset && id > maxSecretChatID) ||
		(id < minSecretChatID && id >= -4000000000000)
}

// GetText returns the message text, for both text messages and media messages
func (m *Message) GetText() string {
	if m.Caption() != "" {
		return m.Caption()
	}

	return m.Text()
}

// GetFormattedText extracts the *FormattedText from the message content if it has text.
func (m *Message) GetFormattedText() (*FormattedText, error) {
	if m != nil {
		if content, ok := formattingValue(m.Content).(MessageText); ok && content.Text != nil {
			return content.Text, nil
		}
	}
	return nil, ErrNoFormattedText
}

// WidgetContent returns the HTML widget content carried by this message, if any.
func (m *Message) WidgetContent() *MessageWidget {
	if m == nil {
		return nil
	}
	content, ok := formattingValue(m.Content).(MessageWidget)
	if !ok {
		return nil
	}
	return &content
}

// GetEntities returns the message entities, for both text messages and media messages.
func (m *Message) GetEntities() []TextEntity {
	if len(m.CaptionEntities()) > 0 {
		return m.CaptionEntities()
	}

	return m.Entities()
}

// IsCommand returns true if the message is a command.
func (m *Message) IsCommand() bool {
	entities := m.Entities()
	if len(entities) == 0 {
		return false
	}

	for _, entity := range entities {
		if _, ok := entity.Type.(*TextEntityTypeBotCommand); ok && entity.Offset == 0 {
			return true
		}
	}
	return false
}

// Args returns the message arguments excluding the command itself.
func (m *Message) Args() string {
	return strings.Join(m.ArgsList(), " ")
}

// ArgsList returns all arguments excluding the command name.
func (m *Message) ArgsList() []string {
	parts := strings.Fields(m.Text())

	if len(parts) < 2 {
		return nil
	}

	return parts[1:]
}

// Arg returns the argument at the given index.
func (m *Message) Arg(index int) string {
	args := m.ArgsList()
	if index < 0 || index >= len(args) {
		return ""
	}

	return args[index]
}

// StartsWith reports whether the message starts with prefix.
func (m *Message) StartsWith(prefix string) bool {
	return strings.HasPrefix(m.GetText(), prefix)
}

// EndsWith reports whether the message ends with suffix.
func (m *Message) EndsWith(suffix string) bool {
	return strings.HasSuffix(m.GetText(), suffix)
}

// TrimmedText returns the message without surrounding spaces.
func (m *Message) TrimmedText() string {
	return strings.TrimSpace(m.GetText())
}

// Empty reports whether the message has any content.
func (m *Message) Empty() bool {
	return strings.TrimSpace(m.GetText()) == ""
}

// SenderID returns the user ID or chat ID of the sender.
func (m *Message) SenderID() int64 {
	if m == nil {
		return 0
	}
	return senderID(m.SenderId)
}

// ChatID returns the chat ID.
func (m *Message) ChatID() int64 {
	if m == nil {
		return 0
	}
	return m.ChatId
}

// ReplyToMessageID returns the ID of the replied message.
func (m *Message) ReplyToMessageID() int64 {
	if m != nil {
		if reply, ok := m.ReplyTo.(*MessageReplyToMessage); ok && reply != nil {
			return reply.MessageId
		}
	}
	return 0
}

// Text returns the text of the message.
func (m *Message) Text() string {
	if text, err := m.GetFormattedText(); err == nil {
		return text.Text
	}
	return ""
}

// Entities returns the entities of the message text.
func (m *Message) Entities() []TextEntity {
	if text, err := m.GetFormattedText(); err == nil {
		return text.Entities
	}
	return nil
}

// Caption returns the caption of the message.
func (m *Message) Caption() string {
	if caption, err := m.GetFormattedCaption(); err == nil {
		return caption.Text
	}
	return ""
}

// GetFormattedCaption extracts the *FormattedText from the message content if it has a caption.
func (m *Message) GetFormattedCaption() (*FormattedText, error) {
	if m == nil {
		return nil, ErrNoFormattedText
	}
	var caption *FormattedText
	switch content := formattingValue(m.Content).(type) {
	case MessageAnimation:
		caption = content.Caption
	case MessageAudio:
		caption = content.Caption
	case MessageDocument:
		caption = content.Caption
	case MessagePhoto:
		caption = content.Caption
	case MessageVideo:
		caption = content.Caption
	case MessageVoiceNote:
		caption = content.Caption
	case MessagePaidMedia:
		caption = content.Caption
	case MessageWidget:
		caption = content.Caption
	}
	if caption == nil {
		return nil, ErrNoFormattedText
	}
	return caption, nil
}

// CaptionEntities returns the entities of the message caption.
func (m *Message) CaptionEntities() []TextEntity {
	if caption, err := m.GetFormattedCaption(); err == nil {
		return caption.Entities
	}
	return nil
}

// Media

// GetFile returns the primary media file attached to the message, or nil.
// For a photo, it returns the file from the largest available photo size.
func (m *Message) GetFile() *File {
	if m == nil {
		return nil
	}
	switch content := m.Content.(type) {
	case *MessagePhoto:
		if content != nil && content.Photo != nil {
			var largest *File
			var largestArea int64
			for _, size := range content.Photo.Sizes {
				area := int64(size.Width) * int64(size.Height)
				if size.Photo != nil && (largest == nil || area >= largestArea) {
					largest, largestArea = size.Photo, area
				}
			}
			return largest
		}
	case *MessageVideo:
		if content != nil && content.Video != nil {
			return content.Video.Video
		}
	case *MessageSticker:
		if content != nil && content.Sticker != nil {
			return content.Sticker.Sticker
		}
	case *MessageAnimation:
		if content != nil && content.Animation != nil {
			return content.Animation.Animation
		}
	case *MessageAudio:
		if content != nil && content.Audio != nil {
			return content.Audio.Audio
		}
	case *MessageDocument:
		if content != nil && content.Document != nil {
			return content.Document.Document
		}
	case *MessageVoiceNote:
		if content != nil && content.VoiceNote != nil {
			return content.VoiceNote.Voice
		}
	case *MessageVideoNote:
		if content != nil && content.VideoNote != nil {
			return content.VideoNote.Video
		}
	}
	return nil
}

// RemoteFileID returns the remote file ID.
func (m *Message) RemoteFileID() string {
	if file := m.GetFile(); file != nil && file.Remote != nil {
		return file.Remote.Id
	}
	return ""
}

// RemoteDuration returns the remote media duration.
func (m *Message) RemoteDuration() int32 {
	if m == nil {
		return 0
	}
	switch content := m.Content.(type) {
	case *MessageVideo:
		if content != nil && content.Video != nil {
			return content.Video.Duration
		}
	case *MessageAnimation:
		if content != nil && content.Animation != nil {
			return content.Animation.Duration
		}
	case *MessageAudio:
		if content != nil && content.Audio != nil {
			return content.Audio.Duration
		}
	case *MessageVoiceNote:
		if content != nil && content.VoiceNote != nil {
			return content.VoiceNote.Duration
		}
	case *MessageVideoNote:
		if content != nil && content.VideoNote != nil {
			return content.VideoNote.Duration
		}
	}
	return 0
}

// RemoteFileSize returns the size, or the expected size if not known yet.
func (m *Message) RemoteFileSize() int64 {
	if file := m.GetFile(); file != nil {
		if file.Size > 0 {
			return file.Size
		}
		return file.ExpectedSize
	}
	return 0
}

// RemoteUniqueFileID returns the remote unique file ID.
func (m *Message) RemoteUniqueFileID() string {
	if file := m.GetFile(); file != nil && file.Remote != nil {
		return file.Remote.UniqueId
	}
	return ""
}

// Download downloads the media file attached to the message.
// It uses the attached File.Id and returns ErrNoMedia if no file is attached.
// Use the client that received the message, since file IDs belong to that client.
func (m *Message) Download(c *Client, priority int32, opts *DownloadFileOpts) (*File, error) {
	fileInfo := m.GetFile()
	if fileInfo == nil {
		return nil, ErrNoMedia
	}
	return c.DownloadFile(fileInfo.Id, priority, opts)
}

// Formatting

// GetRichMessage returns rich content; fetch GetFullRichMessage if IsFull is false.
func (m *Message) GetRichMessage() (*RichMessage, error) {
	if m != nil {
		switch content := formattingValue(m.Content).(type) {
		case MessageRichMessage:
			if content.Message != nil {
				return content.Message, nil
			}
		}
	}
	return nil, ErrNoRichMessage
}

// OriginalRichHTML renders rich content, text or a caption as rich HTML with media references.
func (m *Message) OriginalRichHTML() (string, []InputRichMessageMedia) {
	return m.richFormattingContent().HTML()
}

// OriginalRichMD renders rich content, text or a caption as rich Markdown with media references.
func (m *Message) OriginalRichMD() (string, []InputRichMessageMedia) {
	return m.richFormattingContent().Markdown()
}

func (m *Message) richFormattingContent() *RichMessage {
	if rich, err := m.GetRichMessage(); err == nil {
		return rich
	}
	if text, err := m.GetFormattedText(); err == nil {
		return formattedTextRichMessage(text)
	}
	if caption, err := m.GetFormattedCaption(); err == nil {
		return formattedTextRichMessage(caption)
	}
	return nil
}

// OriginalTextHTML renders ordinary message text or a media caption as HTML.
func (m *Message) OriginalTextHTML() string { return m.originalTextFormat(ParseModeHTML) }

// OriginalTextMD renders ordinary message text or a caption as legacy Markdown.
func (m *Message) OriginalTextMD() string { return m.originalTextFormat(ParseModeMarkdown) }

// OriginalTextMDV2 renders ordinary message text or a caption as MarkdownV2.
func (m *Message) OriginalTextMDV2() string { return m.originalTextFormat(ParseModeMarkdownV2) }

func (m *Message) originalTextFormat(mode string) string {
	if text, err := m.GetFormattedText(); err == nil {
		return text.Format(mode)
	}
	if caption, err := m.GetFormattedCaption(); err == nil {
		return caption.Format(mode)
	}
	return ""
}

// OriginalMD gets the original markdown formatting of a message text.
func (m *Message) OriginalMD() string {
	text, err := m.GetFormattedText()
	if err != nil {
		return ""
	}
	return text.Format(ParseModeMarkdown)
}

// OriginalMDV2 gets the original markdownV2 formatting of a message text.
func (m *Message) OriginalMDV2() string {
	text, err := m.GetFormattedText()
	if err != nil {
		return ""
	}
	return text.Format(ParseModeMarkdownV2)
}

// OriginalHTML gets the original HTML formatting of a message text.
func (m *Message) OriginalHTML() string {
	text, err := m.GetFormattedText()
	if err != nil {
		return ""
	}
	return text.Format(ParseModeHTML)
}

// OriginalCaptionMD gets the original markdown formatting of a message caption.
func (m *Message) OriginalCaptionMD() string {
	caption, err := m.GetFormattedCaption()
	if err != nil {
		return ""
	}
	return caption.Format(ParseModeMarkdown)
}

// OriginalCaptionMDV2 gets the original markdownV2 formatting of a message caption.
func (m *Message) OriginalCaptionMDV2() string {
	caption, err := m.GetFormattedCaption()
	if err != nil {
		return ""
	}
	return caption.Format(ParseModeMarkdownV2)
}

// OriginalCaptionHTML gets the original HTML formatting of a message caption.
func (m *Message) OriginalCaptionHTML() string {
	caption, err := m.GetFormattedCaption()
	if err != nil {
		return ""
	}
	return caption.Format(ParseModeHTML)
}

// Actions

// GetLink returns the message link.
func (m *Message) GetLink(c *Client) (*MessageLink, error) {
	return c.GetMessageLink(m.ChatId, m.Id, nil)
}

// Delete deletes the message.
func (m *Message) Delete(c *Client, opts *DeleteMessagesOpts) error {
	return c.DeleteMessages(m.ChatId, []int64{m.Id}, opts)
}

// Pin pins the message.
func (m *Message) Pin(c *Client, opts *PinChatMessageOpts) error {
	return c.PinChatMessage(m.ChatId, m.Id, opts)
}

// Unpin unpins the message.
func (m *Message) Unpin(c *Client) error {
	return c.UnpinChatMessage(m.ChatId, m.Id)
}

// GetChat returns information about the chat where the message was sent.
func (m *Message) GetChat(c *Client) (*Chat, error) {
	return c.GetChat(m.ChatId)
}

// GetUser returns the user sender, or nil when the sender is a chat or absent.
func (m *Message) GetUser(c *Client) (*User, error) {
	userId := m.SenderID()
	if userId <= 0 {
		return nil, nil
	}
	switch m.SenderId.(type) {
	case *MessageSenderUser, MessageSenderUser:
	default:
		return nil, nil
	}
	return c.GetUser(userId)
}

// LeaveChat leaves the chat where the message was sent.
func (m *Message) LeaveChat(c *Client) error {
	return c.LeaveChat(m.ChatId)
}

// Mention returns an escaped text mention for a user sender, or the title of a
// chat sender. It returns an error if the sender is absent or cannot be fetched.
func (m *Message) Mention(c *Client, parseMode string) (string, error) {
	senderId := m.SenderID()
	if senderId == 0 {
		return "", fmt.Errorf("message sender is absent")
	}
	switch m.SenderId.(type) {
	case *MessageSenderUser, MessageSenderUser:
		user, err := c.GetUser(senderId)
		if err != nil {
			return "", err
		}
		return user.Mention(parseMode), nil
	case *MessageSenderChat, MessageSenderChat:
		chat, err := c.GetChat(senderId)
		if err != nil {
			return "", err
		}
		return chat.Title, nil
	default:
		return "", fmt.Errorf("message sender is absent")
	}
}

// GetMessageProperties returns the message properties.
func (m *Message) GetMessageProperties(c *Client) (*MessageProperties, error) {
	return c.GetMessageProperties(m.ChatId, m.Id)
}

// GetMessageLink returns the message link.
func (m *Message) GetMessageLink(c *Client, opts *GetMessageLinkOpts) (*MessageLink, error) {
	return c.GetMessageLink(m.ChatId, m.Id, opts)
}

// GetRepliedMessage returns the replied message.
func (m *Message) GetRepliedMessage(c *Client) (*Message, error) {
	return c.GetRepliedMessage(m.ChatId, m.Id)
}

// GetChatMember returns member info in the current chat.
func (m *Message) GetChatMember(c *Client) (*ChatMember, error) {
	return c.GetChatMember(m.ChatId, m.SenderId)
}

// SetChatMemberStatus sets chat member status.
func (m *Message) SetChatMemberStatus(c *Client, status ChatMemberStatus) error {
	return c.SetChatMemberStatus(m.ChatId, m.SenderId, status)
}

// Ban bans the message sender.
func (m *Message) Ban(c *Client, opts *BanChatMemberOpts) error {
	return c.BanChatMember(m.ChatId, m.SenderId, opts)
}

// Kick kicks the message sender.
func (m *Message) Kick(c *Client) error {
	return m.SetChatMemberStatus(c, &ChatMemberStatusLeft{})
}

// Restrict restricts the message sender.
func (m *Message) Restrict(c *Client, permissions *ChatPermissions, opts *RestrictChatMemberOpts) error {
	return c.restrictChatMember(m.ChatId, m.SenderId, permissions, opts)
}

// React reacts to the current message.
func (m *Message) React(c *Client, reactionTypes []ReactionType, opts *SetMessageReactionsOpts) error {
	return c.SetMessageReactions(m.ChatId, m.Id, reactionTypes, opts)
}

// ReactEmoji adds an emoji reaction without replacing other chosen reactions.
func (m *Message) ReactEmoji(c *Client, emoji string, opts *AddMessageReactionOpts) error {
	return c.AddMessageReaction(m.ChatId, m.Id, &ReactionTypeEmoji{Emoji: emoji}, opts)
}

// ReactCustomEmoji adds a reaction using a custom emoji identifier.
func (m *Message) ReactCustomEmoji(c *Client, customEmojiId int64, opts *AddMessageReactionOpts) error {
	return c.AddMessageReaction(m.ChatId, m.Id, &ReactionTypeCustomEmoji{CustomEmojiId: customEmojiId}, opts)
}

// Action sends an action in this message's chat. The default action is typing.
func (m *Message) Action(c *Client, opts *SendChatActionOpts) error {
	copyOpts := SendChatActionOpts{}
	if opts != nil {
		copyOpts = *opts
	}
	if copyOpts.Action == nil {
		copyOpts.Action = &ChatActionTyping{}
	}
	return c.SendChatAction(m.ChatId, &copyOpts)
}

// Copy copies message to chat.
func (m *Message) Copy(c *Client, chatId int64, opts *CopyMessageOpts) (*Message, error) {
	return c.CopyMessage(chatId, m.ChatId, m.Id, opts)
}

// Forward forwards message to chat.
func (m *Message) Forward(c *Client, chatId int64, opts *ForwardMessageOpts) (*Message, error) {
	return c.ForwardMessage(chatId, m.ChatId, m.Id, opts)
}

// Editing

// StopLiveLocation stops sharing this message's live location.
func (m *Message) StopLiveLocation(c *Client, opts *EditMessageLiveLocationOpts) (*Message, error) {
	return c.StopMessageLiveLocation(m.ChatId, m.Id, opts)
}

// EditText edits a text message.
func (m *Message) EditText(c *Client, text string, opts *EditMessageTextOpts) (*Message, error) {
	return c.EditMessageText(m.ChatId, m.Id, text, opts)
}

// EditCaption edits the caption of a message.
func (m *Message) EditCaption(c *Client, caption string, opts *EditMessageCaptionOpts) (*Message, error) {
	return c.EditMessageCaption(m.ChatId, m.Id, caption, opts)
}

// EditReplyMarkup replaces or removes this message's reply markup.
func (m *Message) EditReplyMarkup(c *Client, opts *EditMessageReplyMarkupOpts) (*Message, error) {
	return c.EditMessageReplyMarkup(m.ChatId, m.Id, opts)
}

// EditContent edits the message with the given content.
func (m *Message) EditContent(c *Client, content InputMessageContent, opts *EditMessageMediaOpts) (*Message, error) {
	return c.EditContent(m.ChatId, m.Id, content, opts)
}

// EditPhoto replaces this message's photo and caption.
func (m *Message) EditPhoto(c *Client, photo InputFile, opts *EditMessagePhotoOpts) (*Message, error) {
	return c.EditMessagePhoto(m.ChatId, m.Id, photo, opts)
}

// EditVideo replaces this message's video and caption.
func (m *Message) EditVideo(c *Client, video InputFile, opts *EditMessageVideoOpts) (*Message, error) {
	return c.EditMessageVideo(m.ChatId, m.Id, video, opts)
}

// EditAnimation replaces this message's animation and caption.
func (m *Message) EditAnimation(c *Client, animation InputFile, opts *EditMessageAnimationOpts) (*Message, error) {
	return c.EditMessageAnimation(m.ChatId, m.Id, animation, opts)
}

// EditAudio replaces this message's audio and caption.
func (m *Message) EditAudio(c *Client, audio InputFile, opts *EditMessageAudioOpts) (*Message, error) {
	return c.EditMessageAudio(m.ChatId, m.Id, audio, opts)
}

// EditDocument replaces this message's document and caption.
func (m *Message) EditDocument(c *Client, document InputFile, opts *EditMessageDocumentOpts) (*Message, error) {
	return c.EditMessageDocument(m.ChatId, m.Id, document, opts)
}

// Rich editing

// EditRichMessage replaces this message with rich content.
func (m *Message) EditRichMessage(c *Client, message *InputRichMessage, opts *EditRichMessageOpts) (*Message, error) {
	return c.EditRichMessage(m.ChatId, m.Id, message, opts)
}

// EditRichMessageMarkdown replaces this message with rich Markdown.
func (m *Message) EditRichMessageMarkdown(c *Client, text string, opts *EditRichTextOpts) (*Message, error) {
	return c.EditRichMessageMarkdown(m.ChatId, m.Id, text, opts)
}

// EditRichMessageHTML replaces this message with rich HTML.
func (m *Message) EditRichMessageHTML(c *Client, text string, opts *EditRichTextOpts) (*Message, error) {
	return c.EditRichMessageHTML(m.ChatId, m.Id, text, opts)
}

// Replies

// ReplyWidget replies with an HTML widget, preserving caller-owned options.
func (m *Message) ReplyWidget(c *Client, html string, opts *SendWidgetOpts) (*Message, error) {
	copyOpts := SendWidgetOpts{}
	if opts != nil {
		copyOpts = *opts
	}
	if copyOpts.ReplyToMessageID == 0 && copyOpts.ReplyTo == nil {
		copyOpts.ReplyToMessageID = m.Id
	}
	return c.SendWidget(m.ChatId, html, &copyOpts)
}

// ReplySharedWidget replies with an existing shared widget.
func (m *Message) ReplySharedWidget(c *Client, widgetId int64, opts *SendWidgetOpts) (*Message, error) {
	copyOpts := SendWidgetOpts{}
	if opts != nil {
		copyOpts = *opts
	}
	if copyOpts.ReplyToMessageID == 0 && copyOpts.ReplyTo == nil {
		copyOpts.ReplyToMessageID = m.Id
	}
	return c.SendSharedWidget(m.ChatId, widgetId, &copyOpts)
}

// ReplyQuiz replies with a quiz. Explicit reply destinations take precedence.
func (m *Message) ReplyQuiz(c *Client, question string, options []InputPollOption, correctOptionIds []int32, opts *SendQuizOpts) (*Message, error) {
	copyOpts := SendQuizOpts{}
	if opts != nil {
		copyOpts = *opts
	}
	if copyOpts.ReplyToMessageID == 0 && copyOpts.ReplyTo == nil {
		copyOpts.ReplyToMessageID = m.Id
	}
	return c.SendQuiz(m.ChatId, question, options, correctOptionIds, &copyOpts)
}

// ReplyRichMessageMarkdown replies with rich Markdown; for bots only.
func (m *Message) ReplyRichMessageMarkdown(c *Client, text string, opts *SendRichTextOpts) (*Message, error) {
	copyOpts := richReplyOptions(m.Id, opts)
	return c.SendRichMessageMarkdown(m.ChatId, text, &copyOpts)
}

// ReplyRichMessageHTML replies with rich HTML; for bots only.
func (m *Message) ReplyRichMessageHTML(c *Client, text string, opts *SendRichTextOpts) (*Message, error) {
	copyOpts := richReplyOptions(m.Id, opts)
	return c.SendRichMessageHTML(m.ChatId, text, &copyOpts)
}

func richReplyOptions(messageId int64, opts *SendRichTextOpts) SendRichTextOpts {
	copyOpts := SendRichTextOpts{}
	if opts != nil {
		copyOpts = *opts
	}
	if copyOpts.ReplyToMessageID == 0 && copyOpts.ReplyTo == nil {
		copyOpts.ReplyToMessageID = messageId
	}
	return copyOpts
}

// ReplyLivePhoto replies with a live photo, preserving caller-owned options.
func (m *Message) ReplyLivePhoto(c *Client, photo, video InputFile, opts *SendPhotoOpts) (*Message, error) {
	copyOpts := SendPhotoOpts{}
	if opts != nil {
		copyOpts = *opts
	}
	if copyOpts.ReplyToMessageID == 0 && copyOpts.ReplyTo == nil {
		copyOpts.ReplyToMessageID = m.Id
	}
	return c.SendLivePhoto(m.ChatId, photo, video, &copyOpts)
}

// ReplyLiveLocation replies with a live location, preserving caller-owned options.
func (m *Message) ReplyLiveLocation(c *Client, location *LiveLocation, opts *SendLocationOpts) (*Message, error) {
	copyOpts := SendLocationOpts{}
	if opts != nil {
		copyOpts = *opts
	}
	if copyOpts.ReplyToMessageID == 0 && copyOpts.ReplyTo == nil {
		copyOpts.ReplyToMessageID = m.Id
	}
	return c.SendLiveLocation(m.ChatId, location, &copyOpts)
}

// ReplyText replies to the message with text.
func (m *Message) ReplyText(c *Client, text string, opts *SendMessageOpts) (*Message, error) {
	copyOpts := SendMessageOpts{}
	if opts != nil {
		copyOpts = *opts
	}
	opts = &copyOpts

	if opts.ReplyToMessageID == 0 && opts.ReplyTo == nil {
		opts.ReplyToMessageID = m.Id
	}
	return c.SendMessage(m.ChatId, text, opts)
}

// ReplyAlbum replies to the message with an album.
func (m *Message) ReplyAlbum(c *Client, inputMessageContents []InputMessageContent, opts *SendMessageAlbumOpts) (*Messages, error) {
	copyOpts := SendMessageAlbumOpts{}
	if opts != nil {
		copyOpts = *opts
	}
	opts = &copyOpts
	if opts.ReplyTo == nil {
		opts.ReplyTo = &InputMessageReplyToMessage{
			MessageId: m.Id,
		}
	}
	return c.SendMessageAlbum(m.ChatId, inputMessageContents, opts)
}

// ReplyAnimation replies to the message with animation.
func (m *Message) ReplyAnimation(c *Client, animation InputFile, opts *SendAnimationOpts) (*Message, error) {
	copyOpts := SendAnimationOpts{}
	if opts != nil {
		copyOpts = *opts
	}
	opts = &copyOpts
	if opts.ReplyToMessageID == 0 && opts.ReplyTo == nil {
		opts.ReplyToMessageID = m.Id
	}
	return c.SendAnimation(m.ChatId, animation, opts)
}

// ReplyAudio replies to the message with audio.
func (m *Message) ReplyAudio(c *Client, audio InputFile, opts *SendAudioOpts) (*Message, error) {
	copyOpts := SendAudioOpts{}
	if opts != nil {
		copyOpts = *opts
	}
	opts = &copyOpts
	if opts.ReplyToMessageID == 0 && opts.ReplyTo == nil {
		opts.ReplyToMessageID = m.Id
	}
	return c.SendAudio(m.ChatId, audio, opts)
}

// ReplyDocument replies to the message with a document.
func (m *Message) ReplyDocument(c *Client, document InputFile, opts *SendDocumentOpts) (*Message, error) {
	copyOpts := SendDocumentOpts{}
	if opts != nil {
		copyOpts = *opts
	}
	opts = &copyOpts
	if opts.ReplyToMessageID == 0 && opts.ReplyTo == nil {
		opts.ReplyToMessageID = m.Id
	}
	return c.SendDocument(m.ChatId, document, opts)
}

// ReplyPhoto replies to the message with a photo.
func (m *Message) ReplyPhoto(c *Client, photo InputFile, opts *SendPhotoOpts) (*Message, error) {
	copyOpts := SendPhotoOpts{}
	if opts != nil {
		copyOpts = *opts
	}
	opts = &copyOpts
	if opts.ReplyToMessageID == 0 && opts.ReplyTo == nil {
		opts.ReplyToMessageID = m.Id
	}
	return c.SendPhoto(m.ChatId, photo, opts)
}

// ReplyVideo replies to the message with a video.
func (m *Message) ReplyVideo(c *Client, video InputFile, opts *SendVideoOpts) (*Message, error) {
	copyOpts := SendVideoOpts{}
	if opts != nil {
		copyOpts = *opts
	}
	opts = &copyOpts
	if opts.ReplyToMessageID == 0 && opts.ReplyTo == nil {
		opts.ReplyToMessageID = m.Id
	}
	return c.SendVideo(m.ChatId, video, opts)
}

// ReplyVideoNote replies to the message with a video note.
func (m *Message) ReplyVideoNote(c *Client, videoNote InputFile, opts *SendVideoNoteOpts) (*Message, error) {
	copyOpts := SendVideoNoteOpts{}
	if opts != nil {
		copyOpts = *opts
	}
	opts = &copyOpts
	if opts.ReplyToMessageID == 0 && opts.ReplyTo == nil {
		opts.ReplyToMessageID = m.Id
	}
	return c.SendVideoNote(m.ChatId, videoNote, opts)
}

// ReplyVoice replies to the message with a voice note.
func (m *Message) ReplyVoice(c *Client, voice InputFile, opts *SendVoiceOpts) (*Message, error) {
	copyOpts := SendVoiceOpts{}
	if opts != nil {
		copyOpts = *opts
	}
	opts = &copyOpts
	if opts.ReplyToMessageID == 0 && opts.ReplyTo == nil {
		opts.ReplyToMessageID = m.Id
	}
	return c.SendVoice(m.ChatId, voice, opts)
}

// ReplySticker replies to the message with a sticker.
func (m *Message) ReplySticker(c *Client, sticker InputFile, opts *SendStickerOpts) (*Message, error) {
	copyOpts := SendStickerOpts{}
	if opts != nil {
		copyOpts = *opts
	}
	opts = &copyOpts
	if opts.ReplyToMessageID == 0 && opts.ReplyTo == nil {
		opts.ReplyToMessageID = m.Id
	}
	return c.SendSticker(m.ChatId, sticker, opts)
}

// ReplyMediaGroup replies with a validated native TDLib album.
func (m *Message) ReplyMediaGroup(c *Client, media []InputMessageContent, opts *SendMessageAlbumOpts) (*Messages, error) {
	copyOpts := SendMessageAlbumOpts{}
	if opts != nil {
		copyOpts = *opts
	}
	if copyOpts.ReplyTo == nil {
		copyOpts.ReplyTo = &InputMessageReplyToMessage{MessageId: m.Id}
	}
	return c.SendMediaGroup(m.ChatId, media, &copyOpts)
}

// ReplyChecklist replies to the message with a checklist.
func (m *Message) ReplyChecklist(c *Client, checklist *InputChecklist, opts *SendChecklistOpts) (*Message, error) {
	copyOpts := SendChecklistOpts{}
	if opts != nil {
		copyOpts = *opts
	}
	opts = &copyOpts
	if opts.ReplyToMessageID == 0 && opts.ReplyTo == nil {
		opts.ReplyToMessageID = m.Id
	}
	return c.SendChecklist(m.ChatId, checklist, opts)
}

// ReplyContact replies to the message with a contact.
func (m *Message) ReplyContact(c *Client, contact *Contact, opts *SendContactOpts) (*Message, error) {
	copyOpts := SendContactOpts{}
	if opts != nil {
		copyOpts = *opts
	}
	opts = &copyOpts
	if opts.ReplyToMessageID == 0 && opts.ReplyTo == nil {
		opts.ReplyToMessageID = m.Id
	}
	return c.SendContact(m.ChatId, contact, opts)
}

// ReplyDice replies to the message with a dice.
func (m *Message) ReplyDice(c *Client, emoji string, opts *SendDiceOpts) (*Message, error) {
	copyOpts := SendDiceOpts{}
	if opts != nil {
		copyOpts = *opts
	}
	opts = &copyOpts
	if opts.ReplyToMessageID == 0 && opts.ReplyTo == nil {
		opts.ReplyToMessageID = m.Id
	}
	return c.SendDice(m.ChatId, emoji, opts)
}

// ReplyGame replies to the message with a game.
func (m *Message) ReplyGame(c *Client, botUserId int64, gameShortName string, opts *SendGameOpts) (*Message, error) {
	copyOpts := SendGameOpts{}
	if opts != nil {
		copyOpts = *opts
	}
	opts = &copyOpts
	if opts.ReplyToMessageID == 0 && opts.ReplyTo == nil {
		opts.ReplyToMessageID = m.Id
	}
	return c.SendGame(m.ChatId, botUserId, gameShortName, opts)
}

// ReplyInvoice replies to the message with an invoice.
func (m *Message) ReplyInvoice(c *Client, invoice *Invoice, title string, description string, payload []byte, opts *SendInvoiceOpts) (*Message, error) {
	copyOpts := SendInvoiceOpts{}
	if opts != nil {
		copyOpts = *opts
	}
	opts = &copyOpts
	if opts.ReplyToMessageID == 0 && opts.ReplyTo == nil {
		opts.ReplyToMessageID = m.Id
	}
	return c.SendInvoice(m.ChatId, invoice, title, description, payload, opts)
}

// ReplyLocation replies to the message with a location.
func (m *Message) ReplyLocation(c *Client, location *Location, opts *SendLocationOpts) (*Message, error) {
	copyOpts := SendLocationOpts{}
	if opts != nil {
		copyOpts = *opts
	}
	opts = &copyOpts
	if opts.ReplyToMessageID == 0 && opts.ReplyTo == nil {
		opts.ReplyToMessageID = m.Id
	}
	return c.SendLocation(m.ChatId, location, opts)
}

// ReplyPaidMedia replies to the message with paid media.
func (m *Message) ReplyPaidMedia(c *Client, starCount int64, paidMedia []InputPaidMedia, opts *SendPaidMediaOpts) (*Message, error) {
	copyOpts := SendPaidMediaOpts{}
	if opts != nil {
		copyOpts = *opts
	}
	opts = &copyOpts
	if opts.ReplyToMessageID == 0 && opts.ReplyTo == nil {
		opts.ReplyToMessageID = m.Id
	}
	return c.SendPaidMedia(m.ChatId, starCount, paidMedia, opts)
}

// ReplyPoll replies to the message with a poll.
func (m *Message) ReplyPoll(c *Client, question string, options []InputPollOption, opts *SendPollOpts) (*Message, error) {
	copyOpts := SendPollOpts{}
	if opts != nil {
		copyOpts = *opts
	}
	opts = &copyOpts
	if opts.ReplyToMessageID == 0 && opts.ReplyTo == nil {
		opts.ReplyToMessageID = m.Id
	}
	return c.SendPoll(m.ChatId, question, options, opts)
}

// ReplyStakeDice replies to the message with a stake dice.
func (m *Message) ReplyStakeDice(c *Client, stakeGramAmount int64, stateHash string, opts *SendStakeDiceOpts) (*Message, error) {
	copyOpts := SendStakeDiceOpts{}
	if opts != nil {
		copyOpts = *opts
	}
	opts = &copyOpts
	if opts.ReplyToMessageID == 0 && opts.ReplyTo == nil {
		opts.ReplyToMessageID = m.Id
	}
	return c.SendStakeDice(m.ChatId, stakeGramAmount, stateHash, opts)
}

// ReplyStory replies to the message with a story.
func (m *Message) ReplyStory(c *Client, storyPosterChatId int64, storyId int32, opts *SendStoryOpts) (*Message, error) {
	copyOpts := SendStoryOpts{}
	if opts != nil {
		copyOpts = *opts
	}
	opts = &copyOpts
	if opts.ReplyToMessageID == 0 && opts.ReplyTo == nil {
		opts.ReplyToMessageID = m.Id
	}
	return c.SendStory(m.ChatId, storyPosterChatId, storyId, opts)
}

// ReplyVenue replies to the message with a venue.
func (m *Message) ReplyVenue(c *Client, venue *Venue, opts *SendVenueOpts) (*Message, error) {
	copyOpts := SendVenueOpts{}
	if opts != nil {
		copyOpts = *opts
	}
	opts = &copyOpts
	if opts.ReplyToMessageID == 0 && opts.ReplyTo == nil {
		opts.ReplyToMessageID = m.Id
	}
	return c.SendVenue(m.ChatId, venue, opts)
}

// ReplyCopy replies to the message by copying another message.
func (m *Message) ReplyCopy(c *Client, fromChatId int64, messageId int64, opts *CopyMessageOpts) (*Message, error) {
	copyOpts := CopyMessageOpts{}
	if opts != nil {
		copyOpts = *opts
	}
	opts = &copyOpts
	if opts.ReplyToMessageID == 0 && opts.ReplyTo == nil {
		opts.ReplyToMessageID = m.Id
	}
	return c.CopyMessage(m.ChatId, fromChatId, messageId, opts)
}

// ReplyContent replies to the message with the given content.
func (m *Message) ReplyContent(c *Client, content InputMessageContent, opts *SendMessageContentOpts) (*Message, error) {
	copyOpts := SendMessageContentOpts{}
	if opts != nil {
		copyOpts = *opts
	}
	opts = &copyOpts
	if opts.ReplyTo == nil {
		opts.ReplyTo = &InputMessageReplyToMessage{
			MessageId: m.Id,
		}
	}
	return c.SendMessageContent(m.ChatId, content, opts)
}

// ReplyRichMessage replies to the message with a rich message.
func (m *Message) ReplyRichMessage(c *Client, richMessage *InputRichMessage, opts *SendMessageOpts) (*Message, error) {
	copyOpts := SendMessageOpts{}
	if opts != nil {
		copyOpts = *opts
	}
	opts = &copyOpts
	if opts.ReplyToMessageID == 0 && opts.ReplyTo == nil {
		opts.ReplyToMessageID = m.Id
	}
	return c.SendRichMessage(m.ChatId, richMessage, opts)
}

// ReplyForwarded replies to the message by forwarding another message.
func (m *Message) ReplyForwarded(c *Client, fromChatId int64, messageId int64, opts *SendForwardedOpts) (*Message, error) {
	copyOpts := SendForwardedOpts{}
	if opts != nil {
		copyOpts = *opts
	}
	opts = &copyOpts
	if opts.ReplyToMessageID == 0 && opts.ReplyTo == nil {
		opts.ReplyToMessageID = m.Id
	}
	return c.SendForwarded(m.ChatId, fromChatId, messageId, opts)
}

// Button formatting

// OriginalTextWithButtons renders ordinary text or a caption with its inline keyboard.
func (m *Message) OriginalTextWithButtons(parseMode string) (string, error) {
	mode := strings.ToLower(parseMode)
	if mode != ParseModeNone && mode != ParseModeHTML && mode != ParseModeMarkdown && mode != ParseModeMarkdownV2 {
		return "", fmt.Errorf("unsupported text parse mode %q", parseMode)
	}
	text, err := m.GetFormattedText()
	if err != nil {
		text, err = m.GetFormattedCaption()
	}
	if err != nil {
		return "", err
	}
	var keyboard *ReplyMarkupInlineKeyboard
	switch markup := formattingValue(m.ReplyMarkup).(type) {
	case nil:
	case ReplyMarkupInlineKeyboard:
		keyboard = &markup
	default:
		return "", fmt.Errorf("button markup requires an inline keyboard")
	}
	buttons, err := keyboard.Format()
	if err != nil {
		return "", err
	}
	body := text.Format(parseMode)
	if mode == ParseModeHTML {
		body = strings.ReplaceAll(body, "[", "&#91;")
	} else if mode == ParseModeNone {
		body = strings.NewReplacer("\\", "\\\\", "[", "\\[").Replace(body)
	}
	if buttons != "" {
		body += "\n" + buttons
	}
	return body, nil
}

// Web app data

func (m *Message) GetWebAppData() (*MessageWebAppDataReceived, error) {
	if m != nil {
		if content, ok := formattingValue(m.Content).(MessageWebAppDataReceived); ok {
			return &content, nil
		}
	}
	return nil, ErrNoWebAppData
}

func (m *Message) DecodeWebAppData(dst any) error {
	data, err := m.GetWebAppData()
	if err != nil {
		return err
	}
	return json.Unmarshal([]byte(data.Data), dst)
}

// Interface values

func senderID(sender MessageSender) int64 {
	switch s := sender.(type) {
	case MessageSenderUser:
		return s.UserId
	case *MessageSenderUser:
		if s != nil {
			return s.UserId
		}
	case MessageSenderChat:
		return s.ChatId
	case *MessageSenderChat:
		if s != nil {
			return s.ChatId
		}
	}
	return 0
}

// SenderUserID returns the sender's user ID, or 0 for a chat sender.
func (m *Message) SenderUserID() int64 {
	if m == nil {
		return 0
	}
	switch s := m.SenderId.(type) {
	case MessageSenderUser:
		return s.UserId
	case *MessageSenderUser:
		if s != nil {
			return s.UserId
		}
	}
	return 0
}

// SenderChatID returns the sender's chat ID, or 0 for a user sender.
func (m *Message) SenderChatID() int64 {
	if m == nil {
		return 0
	}
	switch s := m.SenderId.(type) {
	case MessageSenderChat:
		return s.ChatId
	case *MessageSenderChat:
		if s != nil {
			return s.ChatId
		}
	}
	return 0
}

// GuestBotCallerID returns the user or chat ID that called the guest bot.
func (m *Message) GuestBotCallerID() int64 {
	if m == nil {
		return 0
	}
	return senderID(m.GuestBotCallerId)
}

// ReceiverID returns the user or chat ID of an ephemeral message receiver.
func (m *Message) ReceiverID() int64 {
	if m == nil {
		return 0
	}
	return senderID(m.ReceiverId)
}

// ForwardSenderID returns the original user or chat ID for a forwarded message.
func (m *Message) ForwardSenderID() int64 {
	if m == nil || m.ForwardInfo == nil {
		return 0
	}
	switch origin := m.ForwardInfo.Origin.(type) {
	case MessageOriginUser:
		return origin.SenderUserId
	case *MessageOriginUser:
		if origin != nil {
			return origin.SenderUserId
		}
	case MessageOriginChat:
		return origin.SenderChatId
	case *MessageOriginChat:
		if origin != nil {
			return origin.SenderChatId
		}
	case MessageOriginChannel:
		return origin.ChatId
	case *MessageOriginChannel:
		if origin != nil {
			return origin.ChatId
		}
	}
	return 0
}

// ReplyToChatID returns the replied-to message's chat ID, if known.
func (m *Message) ReplyToChatID() int64 {
	if m == nil {
		return 0
	}
	switch reply := m.ReplyTo.(type) {
	case MessageReplyToMessage:
		return reply.ChatId
	case *MessageReplyToMessage:
		if reply != nil {
			return reply.ChatId
		}
	}
	return 0
}

// ReplyToStoryID returns the story ID when this message replies to a story.
func (m *Message) ReplyToStoryID() int32 {
	if m == nil {
		return 0
	}
	switch reply := m.ReplyTo.(type) {
	case MessageReplyToStory:
		return reply.StoryId
	case *MessageReplyToStory:
		if reply != nil {
			return reply.StoryId
		}
	}
	return 0
}

// IsSendPending reports whether TDLib is still sending this message.
func (m *Message) IsSendPending() bool {
	if m == nil {
		return false
	}
	switch state := m.SendingState.(type) {
	case MessageSendingStatePending:
		return true
	case *MessageSendingStatePending:
		return state != nil
	}
	return false
}

// SendError returns the failure reported for an unsent message, if any.
func (m *Message) SendError() *Error {
	if m == nil {
		return nil
	}
	switch state := m.SendingState.(type) {
	case MessageSendingStateFailed:
		return state.Error
	case *MessageSendingStateFailed:
		if state != nil {
			return state.Error
		}
	}
	return nil
}
