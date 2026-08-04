package domain

type ListenerStatus string

const (
	ListenerOffline      ListenerStatus = "offline"
	ListenerConnecting   ListenerStatus = "connecting"
	ListenerConnected    ListenerStatus = "connected"
	ListenerDisconnected ListenerStatus = "disconnected"
)

type ContactSyncStatus string

const (
	ContactSyncIdle    ContactSyncStatus = "idle"
	ContactSyncRunning ContactSyncStatus = "syncing"
	ContactSyncDone    ContactSyncStatus = "synced"
	ContactSyncFailed  ContactSyncStatus = "failed"
)

type AppStatus struct {
	Listener      ListenerStatus
	Contacts      ContactSyncStatus
	ListenerError string
	ContactError  string
}
