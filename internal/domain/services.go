package domain

import (
	"context"
)

// UserService defines operations for user management
type UserService interface {
	GetUser(ctx context.Context, id string) (*User, error)
	CreateUser(ctx context.Context, user *User) error
	UpsertUser(ctx context.Context, user *User) error
	UpdateUser(ctx context.Context, user *User) error
	DeleteUser(ctx context.Context, id string) error
}

// ConversationService defines operations for conversation management
type ConversationService interface {
	GetConversation(ctx context.Context, id string) (*Conversation, error)
	CreateConversation(ctx context.Context, conv *Conversation) error
	UpsertConversation(ctx context.Context, conv *Conversation) error
	UpdateConversation(ctx context.Context, conv *Conversation) error
	DeleteConversation(ctx context.Context, id string) error
	GetConversationsByUser(ctx context.Context, userLocalID string) ([]*Conversation, error)
	GetChatsByUser(ctx context.Context, userLocalID string) ([]*Chat, error)
}

// MessageService defines operations for message management
type MessageService interface {
	GetMessage(ctx context.Context, id string) (*Message, error)
	CreateMessage(ctx context.Context, msg *Message) error
	UpsertMessage(ctx context.Context, msg *Message) error
	UpdateMessage(ctx context.Context, msg *Message) error
	DeleteMessage(ctx context.Context, id string) error
	GetMessagesByThread(ctx context.Context, userLocalID, threadID string, threadType ThreadType) ([]*Message, error)
}

// GroupService defines operations for group management
type GroupService interface {
	GetGroup(ctx context.Context, id string) (*Group, error)
	CreateGroup(ctx context.Context, group *Group) error
	UpsertGroup(ctx context.Context, group *Group) error
	UpdateGroup(ctx context.Context, group *Group) error
	DeleteGroup(ctx context.Context, id string) error
}

// LocalSessionService defines operations for local session management
type LocalSessionService interface {
	GetLocalSession(ctx context.Context, id string) (*LocalSession, error)
	CreateLocalSession(ctx context.Context, session *LocalSession) error
	UpsertLocalSession(ctx context.Context, session *LocalSession) error
	UpdateLocalSession(ctx context.Context, session *LocalSession) error
	DeleteLocalSession(ctx context.Context, id string) error
	GetLocalSessionByUser(ctx context.Context, userID string) (*LocalSession, error)
}
