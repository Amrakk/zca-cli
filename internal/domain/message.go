package domain

// Message represents a message in the domain
type Message struct {
	ID          string     `json:"id"`
	UserLocalID string     `json:"user_local_id"`
	ThreadID    string     `json:"thread_id"`
	SenderID    string     `json:"sender_id"`
	SenderName  string     `json:"sender_name"`
	IsSelf      bool       `json:"is_self"`
	ThreadType  ThreadType `json:"thread_type"`
	Data        string     `json:"data"`
	CreatedAt   int64      `json:"created_at"`
}

// NewMessage creates a new Message
func NewMessage(
	id, userLocalID, threadID, senderID, senderName string,
	isSelf bool,
	threadType ThreadType,
	createdAt int64,
) *Message {
	return &Message{
		ID:          id,
		UserLocalID: userLocalID,
		ThreadID:    threadID,
		SenderID:    senderID,
		SenderName:  senderName,
		IsSelf:      isSelf,
		ThreadType:  threadType,
		CreatedAt:   createdAt,
	}
}
