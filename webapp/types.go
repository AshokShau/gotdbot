// Package webapp provides Telegram Mini App init-data validation, deep links,
// and Go representations of Mini App state and JavaScript SDK event payloads.
package webapp

import (
	"encoding/json"
	"net/url"
)

// WebAppInitData contains launch data from Telegram Mini Apps. Validate the raw
// init data before trusting its user, chat, or authorization fields.
type WebAppInitData struct {
	QueryID                string      `json:"query_id,omitempty"`
	ChatJoinRequestQueryID string      `json:"chat_join_request_query_id,omitempty"`
	User                   *WebAppUser `json:"user,omitempty"`
	Receiver               *WebAppUser `json:"receiver,omitempty"`
	Chat                   *WebAppChat `json:"chat,omitempty"`
	ChatType               ChatType    `json:"chat_type,omitempty"`
	ChatInstance           string      `json:"chat_instance,omitempty"`
	StartParam             string      `json:"start_param,omitempty"`
	CanSendAfter           int64       `json:"can_send_after,omitempty"`
	AuthDate               int64       `json:"auth_date"`
	Hash                   string      `json:"hash"`
	Signature              string      `json:"signature,omitempty"`
	// Raw is the original query string, retained for verification and inspection.
	Raw string `json:"-"`
	// Values contains the parsed query parameters, including fields not modeled here.
	Values url.Values `json:"-"`
}

// WebAppUser describes a Telegram user supplied in Mini App init data.
type WebAppUser struct {
	ID                    int64  `json:"id"`
	IsBot                 bool   `json:"is_bot,omitempty"`
	FirstName             string `json:"first_name"`
	LastName              string `json:"last_name,omitempty"`
	Username              string `json:"username,omitempty"`
	LanguageCode          string `json:"language_code,omitempty"`
	IsPremium             bool   `json:"is_premium,omitempty"`
	AddedToAttachmentMenu bool   `json:"added_to_attachment_menu,omitempty"`
	AllowsWriteToPM       bool   `json:"allows_write_to_pm,omitempty"`
	PhotoURL              string `json:"photo_url,omitempty"`
}

// WebAppChat describes the chat from which a Mini App was opened.
type WebAppChat struct {
	ID       int64    `json:"id"`
	Type     ChatType `json:"type"`
	Title    string   `json:"title"`
	Username string   `json:"username,omitempty"`
	PhotoURL string   `json:"photo_url,omitempty"`
}

// ChatType identifies a Mini App chat context.
type ChatType string

const (
	ChatTypeSender     ChatType = "sender"
	ChatTypePrivate    ChatType = "private"
	ChatTypeGroup      ChatType = "group"
	ChatTypeSupergroup ChatType = "supergroup"
	ChatTypeChannel    ChatType = "channel"
)

// ThemeParams contains the colors provided by the Telegram Mini App theme.
type ThemeParams struct {
	BGColor                string `json:"bg_color,omitempty"`
	TextColor              string `json:"text_color,omitempty"`
	HintColor              string `json:"hint_color,omitempty"`
	LinkColor              string `json:"link_color,omitempty"`
	ButtonColor            string `json:"button_color,omitempty"`
	ButtonTextColor        string `json:"button_text_color,omitempty"`
	SecondaryBGColor       string `json:"secondary_bg_color,omitempty"`
	HeaderBGColor          string `json:"header_bg_color,omitempty"`
	BottomBarBGColor       string `json:"bottom_bar_bg_color,omitempty"`
	AccentTextColor        string `json:"accent_text_color,omitempty"`
	SectionBGColor         string `json:"section_bg_color,omitempty"`
	SectionHeaderTextColor string `json:"section_header_text_color,omitempty"`
	SectionSeparatorColor  string `json:"section_separator_color,omitempty"`
	SubtitleTextColor      string `json:"subtitle_text_color,omitempty"`
	DestructiveTextColor   string `json:"destructive_text_color,omitempty"`
}

// StoryShareParams is the payload passed when sharing a story from a Mini App.
type StoryShareParams struct {
	Text       string           `json:"text,omitempty"`
	WidgetLink *StoryWidgetLink `json:"widget_link,omitempty"`
}

// StoryWidgetLink adds a named URL button to a shared story.
type StoryWidgetLink struct {
	URL  string `json:"url"`
	Name string `json:"name,omitempty"`
}

// ScanQrPopupParams controls the text shown by Telegram's QR scanner.
type ScanQrPopupParams struct {
	Text string `json:"text,omitempty"`
}

// PopupParams configures a Telegram Mini App popup and its buttons.
type PopupParams struct {
	Title   string        `json:"title,omitempty"`
	Message string        `json:"message"`
	Buttons []PopupButton `json:"buttons,omitempty"`
}

// PopupButton is one action in a Mini App popup.
type PopupButton struct {
	ID   string          `json:"id,omitempty"`
	Type PopupButtonType `json:"type,omitempty"`
	Text string          `json:"text,omitempty"`
}

// PopupButtonType selects Telegram's built-in popup button style.
type PopupButtonType string

const (
	PopupButtonDefault     PopupButtonType = "default"
	PopupButtonOK          PopupButtonType = "ok"
	PopupButtonClose       PopupButtonType = "close"
	PopupButtonCancel      PopupButtonType = "cancel"
	PopupButtonDestructive PopupButtonType = "destructive"
)

// EmojiStatusParams sets how long a requested emoji status remains active.
type EmojiStatusParams struct {
	Duration int64 `json:"duration,omitempty"`
}

// DownloadFileParams identifies a file Telegram should download for the user.
type DownloadFileParams struct {
	URL      string `json:"url"`
	FileName string `json:"file_name"`
}

// SafeAreaInset gives the device inset on each edge, in CSS pixels.
type SafeAreaInset struct {
	Top    int `json:"top"`
	Bottom int `json:"bottom"`
	Left   int `json:"left"`
	Right  int `json:"right"`
}

// ContentSafeAreaInset gives the insets applied to Mini App content.
type ContentSafeAreaInset SafeAreaInset

// BiometricRequestAccessParams explains why the Mini App requests biometric access.
type BiometricRequestAccessParams struct {
	Reason string `json:"reason,omitempty"`
}

// BiometricAuthenticateParams explains a biometric authentication request.
type BiometricAuthenticateParams struct {
	Reason string `json:"reason,omitempty"`
}

// AccelerometerStartParams sets the accelerometer update interval in milliseconds.
type AccelerometerStartParams struct {
	RefreshRate int `json:"refresh_rate,omitempty"`
}

// DeviceOrientationStartParams controls orientation updates and absolute readings.
type DeviceOrientationStartParams struct {
	RefreshRate  int  `json:"refresh_rate,omitempty"`
	NeedAbsolute bool `json:"need_absolute,omitempty"`
}

// GyroscopeStartParams sets the gyroscope update interval in milliseconds.
type GyroscopeStartParams struct {
	RefreshRate int `json:"refresh_rate,omitempty"`
}

// LocationData contains a location reading and optional accuracy measurements.
type LocationData struct {
	Latitude           float64  `json:"latitude"`
	Longitude          float64  `json:"longitude"`
	Altitude           *float64 `json:"altitude"`
	Course             *float64 `json:"course"`
	Speed              *float64 `json:"speed"`
	HorizontalAccuracy *float64 `json:"horizontal_accuracy"`
	VerticalAccuracy   *float64 `json:"vertical_accuracy"`
	CourseAccuracy     *float64 `json:"course_accuracy"`
	SpeedAccuracy      *float64 `json:"speed_accuracy"`
}

// OpenLinkOptions controls how Telegram opens a URL from a Mini App.
type OpenLinkOptions struct {
	TryInstantView bool `json:"try_instant_view,omitempty"`
}

// BottomButtonParams updates a Mini App main or secondary button. Pointer fields
// distinguish omitted settings from values that explicitly clear or disable them.
type BottomButtonParams struct {
	IconCustomEmojiID *string `json:"icon_custom_emoji_id,omitempty"`
	Text              *string `json:"text,omitempty"`
	Color             *string `json:"color,omitempty"`
	TextColor         *string `json:"text_color,omitempty"`
	HasShineEffect    *bool   `json:"has_shine_effect,omitempty"`
	Position          *string `json:"position,omitempty"`
	IsActive          *bool   `json:"is_active,omitempty"`
	IsVisible         *bool   `json:"is_visible,omitempty"`
}

// ServerlessError is an error response returned by the Mini App serverless API.
type ServerlessError struct {
	Message    string          `json:"message"`
	Type       string          `json:"type,omitempty"`
	Status     int             `json:"status"`
	Parameters json.RawMessage `json:"parameters,omitempty"`
}

// Error returns the serverless error message.
func (e *ServerlessError) Error() string { return e.Message }
