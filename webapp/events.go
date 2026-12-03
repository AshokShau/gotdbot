package webapp

// EventType names an event emitted by Telegram's Mini App JavaScript SDK.
type EventType string

const (
	EventActivated                  EventType = "activated"
	EventDeactivated                EventType = "deactivated"
	EventThemeChanged               EventType = "themeChanged"
	EventViewportChanged            EventType = "viewportChanged"
	EventSafeAreaChanged            EventType = "safeAreaChanged"
	EventContentSafeAreaChanged     EventType = "contentSafeAreaChanged"
	EventMainButtonClicked          EventType = "mainButtonClicked"
	EventSecondaryButtonClicked     EventType = "secondaryButtonClicked"
	EventBackButtonClicked          EventType = "backButtonClicked"
	EventSettingsButtonClicked      EventType = "settingsButtonClicked"
	EventInvoiceClosed              EventType = "invoiceClosed"
	EventPopupClosed                EventType = "popupClosed"
	EventQrTextReceived             EventType = "qrTextReceived"
	EventScanQrPopupClosed          EventType = "scanQrPopupClosed"
	EventClipboardTextReceived      EventType = "clipboardTextReceived"
	EventWriteAccessRequested       EventType = "writeAccessRequested"
	EventContactRequested           EventType = "contactRequested"
	EventBiometricManagerUpdated    EventType = "biometricManagerUpdated"
	EventBiometricAuthRequested     EventType = "biometricAuthRequested"
	EventBiometricTokenUpdated      EventType = "biometricTokenUpdated"
	EventFullscreenChanged          EventType = "fullscreenChanged"
	EventFullscreenFailed           EventType = "fullscreenFailed"
	EventHomeScreenAdded            EventType = "homeScreenAdded"
	EventHomeScreenChecked          EventType = "homeScreenChecked"
	EventAccelerometerStarted       EventType = "accelerometerStarted"
	EventAccelerometerStopped       EventType = "accelerometerStopped"
	EventAccelerometerChanged       EventType = "accelerometerChanged"
	EventAccelerometerFailed        EventType = "accelerometerFailed"
	EventDeviceOrientationStarted   EventType = "deviceOrientationStarted"
	EventDeviceOrientationStopped   EventType = "deviceOrientationStopped"
	EventDeviceOrientationChanged   EventType = "deviceOrientationChanged"
	EventDeviceOrientationFailed    EventType = "deviceOrientationFailed"
	EventGyroscopeStarted           EventType = "gyroscopeStarted"
	EventGyroscopeStopped           EventType = "gyroscopeStopped"
	EventGyroscopeChanged           EventType = "gyroscopeChanged"
	EventGyroscopeFailed            EventType = "gyroscopeFailed"
	EventLocationManagerUpdated     EventType = "locationManagerUpdated"
	EventLocationRequested          EventType = "locationRequested"
	EventShareMessageSent           EventType = "shareMessageSent"
	EventShareMessageFailed         EventType = "shareMessageFailed"
	EventEmojiStatusSet             EventType = "emojiStatusSet"
	EventEmojiStatusFailed          EventType = "emojiStatusFailed"
	EventEmojiStatusAccessRequested EventType = "emojiStatusAccessRequested"
	EventFileDownloadRequested      EventType = "fileDownloadRequested"
)

// InvoiceStatus is the result reported when a Mini App invoice closes.
type InvoiceStatus string

const (
	InvoicePaid      InvoiceStatus = "paid"
	InvoiceCancelled InvoiceStatus = "cancelled"
	InvoiceFailed    InvoiceStatus = "failed"
	InvoicePending   InvoiceStatus = "pending"
)

// PermissionStatus is the user's response to an access request.
type PermissionStatus string

const (
	PermissionAllowed   PermissionStatus = "allowed"
	PermissionCancelled PermissionStatus = "cancelled"
)

// HomeScreenStatus reports whether the Mini App was added to the home screen.
type HomeScreenStatus string

const (
	HomeScreenUnsupported HomeScreenStatus = "unsupported"
	HomeScreenUnknown     HomeScreenStatus = "unknown"
	HomeScreenAdded       HomeScreenStatus = "added"
	HomeScreenMissed      HomeScreenStatus = "missed"
)

const (
	ErrorUnsupported           = "UNSUPPORTED"
	ErrorAlreadyFullscreen     = "ALREADY_FULLSCREEN"
	ErrorMessageExpired        = "MESSAGE_EXPIRED"
	ErrorMessageSendFailed     = "MESSAGE_SEND_FAILED"
	ErrorUserDeclined          = "USER_DECLINED"
	ErrorUnknown               = "UNKNOWN_ERROR"
	ErrorSuggestedEmojiInvalid = "SUGGESTED_EMOJI_INVALID"
	ErrorDurationInvalid       = "DURATION_INVALID"
	ErrorServer                = "SERVER_ERROR"
	ContactSent                = "sent"
	ContactCancelled           = "cancelled"
	FileDownloading            = "downloading"
	FileDownloadCancelled      = "cancelled"
)

// ViewportChangedEvent reports whether the new viewport size is stable.
type ViewportChangedEvent struct {
	IsStateStable bool `json:"isStateStable"`
}

// InvoiceClosedEvent identifies a closed invoice and its payment status.
type InvoiceClosedEvent struct {
	URL    string        `json:"url"`
	Status InvoiceStatus `json:"status"`
}

// PopupClosedEvent contains the selected button ID, or nil when dismissed.
type PopupClosedEvent struct {
	ButtonID *string `json:"button_id"`
}

// QrTextReceivedEvent contains text read by Telegram's QR scanner.
type QrTextReceivedEvent struct {
	Data string `json:"data"`
}

// ClipboardTextReceivedEvent contains clipboard text when access succeeds.
type ClipboardTextReceivedEvent struct {
	Data *string `json:"data"`
}

// WriteAccessRequestedEvent reports the result of a write access request.
type WriteAccessRequestedEvent struct {
	Status PermissionStatus `json:"status"`
}

// ContactRequestedEvent reports the result of a contact sharing request.
type ContactRequestedEvent struct {
	Status string `json:"status"`
}

// BiometricAuthRequestedEvent reports the result of biometric authentication.
type BiometricAuthRequestedEvent struct {
	IsAuthenticated bool   `json:"isAuthenticated"`
	BiometricToken  string `json:"biometricToken,omitempty"`
}

// BiometricTokenUpdatedEvent reports whether Telegram saved a new biometric token.
type BiometricTokenUpdatedEvent struct {
	IsUpdated bool `json:"isUpdated"`
}

// ErrorEvent contains a Mini App SDK error code.
type ErrorEvent struct {
	Error string `json:"error"`
}

// FullscreenFailedEvent reports why entering fullscreen mode failed.
type FullscreenFailedEvent = ErrorEvent

// AccelerometerFailedEvent reports an accelerometer error.
type AccelerometerFailedEvent = ErrorEvent

// DeviceOrientationFailedEvent reports a device orientation error.
type DeviceOrientationFailedEvent = ErrorEvent

// GyroscopeFailedEvent reports a gyroscope error.
type GyroscopeFailedEvent = ErrorEvent

// ShareMessageFailedEvent reports a message sharing error.
type ShareMessageFailedEvent = ErrorEvent

// EmojiStatusFailedEvent reports an emoji status error.
type EmojiStatusFailedEvent = ErrorEvent

// HomeScreenCheckedEvent reports the Mini App's home screen status.
type HomeScreenCheckedEvent struct {
	Status HomeScreenStatus `json:"status"`
}

// LocationRequestedEvent contains the requested location when available.
type LocationRequestedEvent struct {
	LocationData *LocationData `json:"locationData"`
}

// EmojiStatusAccessRequestedEvent reports the result of an emoji status access request.
type EmojiStatusAccessRequestedEvent = WriteAccessRequestedEvent

// FileDownloadRequestedEvent reports whether a requested download started.
type FileDownloadRequestedEvent struct {
	Status string `json:"status"`
}
