package domain

// Message represents a message in the domain
type Message struct {
	ID          string  `json:"id"`
	UserLocalID string  `json:"user_local_id"`
	ThreadID    string  `json:"thread_id"`
	IsSelf      bool    `json:"is_self"`
	IsGroup     int64   `json:"is_group"`
	Data        *string `json:"data"`
}

// NewMessage creates a new Message
func NewMessage(id, userLocalID, threadID string, isSelf bool, isGroup int64) *Message {
	return &Message{
		ID:          id,
		UserLocalID: userLocalID,
		ThreadID:    threadID,
		IsSelf:      isSelf,
		IsGroup:     isGroup,
	}
}

// SetData sets the message data
func (m *Message) SetData(data string) {
	m.Data = &data
}

// ClearData clears the message data
func (m *Message) ClearData() {
	m.Data = nil
}

// GetContent returns the message content, or empty string if nil
func (m *Message) GetContent() string {
	if m.Data == nil {
		return ""
	}
	return *m.Data
}

// IsFromSelf returns true if the message is from the current user
func (m *Message) IsFromSelf() bool {
	return m.IsSelf
}

// IsGroupMessage returns true if the message is in a group
func (m *Message) IsGroupMessage() bool {
	return m.IsGroup == 1
}
