package domain

type ThreadType int64

const (
	ThreadTypeUser ThreadType = iota
	ThreadTypeGroup
)

func (t ThreadType) IsValid() bool {
	return t == ThreadTypeUser || t == ThreadTypeGroup
}

// Conversation represents a conversation in the domain
type Conversation struct {
	ID              string     `json:"id"`
	UserLocalID     string     `json:"user_local_id"`
	ThreadID        string     `json:"thread_id"`
	ThreadType      ThreadType `json:"thread_type"`
	LastMessageID   string     `json:"last_message_id"`
	LastInteraction int64      `json:"last_interaction"`
}

// Chat is the conversation summary shown in the chat list.
type Chat struct {
	ID              string
	UserLocalID     string
	ThreadID        string
	ThreadType      ThreadType
	Name            string
	LastMessage     string
	LastInteraction int64
}

// NewConversation creates a new Conversation
func NewConversation(id, userLocalID, threadID string, threadType ThreadType) *Conversation {
	return &Conversation{
		ID:          id,
		UserLocalID: userLocalID,
		ThreadID:    threadID,
		ThreadType:  threadType,
	}
}

// UpdateLastMessage updates the last message ID
func (c *Conversation) UpdateLastMessage(messageID string) {
	c.LastMessageID = messageID
}

// UpdateLastInteraction updates the last interaction timestamp
func (c *Conversation) UpdateLastInteraction(timestamp int64) {
	c.LastInteraction = timestamp
}
