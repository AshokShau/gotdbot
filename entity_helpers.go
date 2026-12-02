package gotdbot

// MessageSenderID returns the chat's selected message sender ID, if any.
func (chat *Chat) MessageSenderID() int64 {
	if chat == nil {
		return 0
	}
	return senderID(chat.MessageSenderId)
}

// AllowsAllReactions reports whether the chat accepts every available reaction.
func (chat *Chat) AllowsAllReactions() bool {
	if chat == nil {
		return false
	}
	switch r := chat.AvailableReactions.(type) {
	case ChatAvailableReactionsAll:
		return true
	case *ChatAvailableReactionsAll:
		return r != nil
	}
	return false
}

// AllowedReactions returns the chat's explicit reaction list, if it has one.
func (chat *Chat) AllowedReactions() []ReactionType {
	if chat == nil {
		return nil
	}
	switch r := chat.AvailableReactions.(type) {
	case ChatAvailableReactionsSome:
		return append([]ReactionType(nil), r.Reactions...)
	case *ChatAvailableReactionsSome:
		if r != nil {
			return append([]ReactionType(nil), r.Reactions...)
		}
	}
	return nil
}

// IsPrivate reports whether this is an ordinary chat with a user.
func (chat *Chat) IsPrivate() bool {
	if chat == nil {
		return false
	}
	switch t := chat.Type.(type) {
	case ChatTypePrivate:
		return true
	case *ChatTypePrivate:
		return t != nil
	}
	return false
}

// IsGroup reports whether this is a basic group.
func (chat *Chat) IsGroup() bool {
	if chat == nil {
		return false
	}
	switch t := chat.Type.(type) {
	case ChatTypeBasicGroup:
		return true
	case *ChatTypeBasicGroup:
		return t != nil
	}
	return false
}

// IsSupergroup reports whether this is a supergroup rather than a channel.
func (chat *Chat) IsSupergroup() bool {
	if chat == nil {
		return false
	}
	switch t := chat.Type.(type) {
	case ChatTypeSupergroup:
		return !t.IsChannel
	case *ChatTypeSupergroup:
		return t != nil && !t.IsChannel
	}
	return false
}

// IsChannel reports whether this chat is a channel.
func (chat *Chat) IsChannel() bool {
	if chat == nil {
		return false
	}
	switch t := chat.Type.(type) {
	case ChatTypeSupergroup:
		return t.IsChannel
	case *ChatTypeSupergroup:
		return t != nil && t.IsChannel
	}
	return false
}

// IsSecret reports whether this is a secret chat.
func (chat *Chat) IsSecret() bool {
	if chat == nil {
		return false
	}
	switch t := chat.Type.(type) {
	case ChatTypeSecret:
		return true
	case *ChatTypeSecret:
		return t != nil
	}
	return false
}

// UserID returns the other user's ID for a private or secret chat.
func (chat *Chat) UserID() int64 {
	if chat == nil {
		return 0
	}
	switch t := chat.Type.(type) {
	case ChatTypePrivate:
		return t.UserId
	case *ChatTypePrivate:
		if t != nil {
			return t.UserId
		}
	case ChatTypeSecret:
		return t.UserId
	case *ChatTypeSecret:
		if t != nil {
			return t.UserId
		}
	}
	return 0
}

// GroupID returns the basic group or supergroup ID, which is not a chat ID.
func (chat *Chat) GroupID() int64 {
	if chat == nil {
		return 0
	}
	switch t := chat.Type.(type) {
	case ChatTypeBasicGroup:
		return t.BasicGroupId
	case *ChatTypeBasicGroup:
		if t != nil {
			return t.BasicGroupId
		}
	case ChatTypeSupergroup:
		return t.SupergroupId
	case *ChatTypeSupergroup:
		if t != nil {
			return t.SupergroupId
		}
	}
	return 0
}

// IsBot reports whether this user is a bot.
func (user *User) IsBot() bool {
	if user == nil {
		return false
	}
	switch t := user.Type.(type) {
	case UserTypeBot:
		return true
	case *UserTypeBot:
		return t != nil
	}
	return false
}

// IsDeleted reports whether this user is deleted.
func (user *User) IsDeleted() bool {
	if user == nil {
		return false
	}
	switch t := user.Type.(type) {
	case UserTypeDeleted:
		return true
	case *UserTypeDeleted:
		return t != nil
	}
	return false
}

// IsOnline reports whether Telegram currently marks the user's status as online.
func (user *User) IsOnline() bool {
	if user == nil {
		return false
	}
	switch status := user.Status.(type) {
	case UserStatusOnline:
		return true
	case *UserStatusOnline:
		return status != nil
	}
	return false
}
