package domain

import (
	"context"

	"github.com/amrakk/zca-cli/internal/db"
)

// messageService implements MessageService
type messageService struct {
	queries db.Querier
}

// Private conversion methods for messageService
func (s *messageService) messageFromDB(dbMsg db.Message) *Message {
	msg := &Message{
		ID:          dbMsg.ID,
		UserLocalID: dbMsg.UserLocalID,
		ThreadID:    dbMsg.ThreadID,
		SenderID:    dbMsg.SenderID,
		SenderName:  dbMsg.SenderName,
		IsSelf:      dbMsg.IsSelf,
		IsGroup:     dbMsg.IsGroup,
		Data:        dbMsg.Data,
		CreatedAt:   dbMsg.CreatedAt,
	}

	return msg
}

func (s *messageService) messageToDB(domainMsg *Message) db.Message {
	dbMsg := db.Message{
		ID:          domainMsg.ID,
		UserLocalID: domainMsg.UserLocalID,
		ThreadID:    domainMsg.ThreadID,
		SenderID:    domainMsg.SenderID,
		SenderName:  domainMsg.SenderName,
		IsSelf:      domainMsg.IsSelf,
		IsGroup:     domainMsg.IsGroup,
		Data:        domainMsg.Data,
		CreatedAt:   domainMsg.CreatedAt,
	}

	return dbMsg
}

// NewMessageService creates a new message service
func NewMessageService(queries db.Querier) MessageService {
	return &messageService{queries: queries}
}

func (s *messageService) GetMessage(ctx context.Context, id string) (*Message, error) {
	dbMsg, err := s.queries.GetMessage(ctx, id)
	if err != nil {
		return nil, err
	}
	return s.messageFromDB(dbMsg), nil
}

func (s *messageService) CreateMessage(ctx context.Context, msg *Message) error {
	dbMsg := s.messageToDB(msg)
	return s.queries.CreateMessage(ctx, db.CreateMessageParams{ //nolint:staticcheck
		ID:          dbMsg.ID,
		UserLocalID: dbMsg.UserLocalID,
		ThreadID:    dbMsg.ThreadID,
		SenderID:    dbMsg.SenderID,
		SenderName:  dbMsg.SenderName,
		IsSelf:      dbMsg.IsSelf,
		IsGroup:     dbMsg.IsGroup,
		Data:        dbMsg.Data,
		CreatedAt:   dbMsg.CreatedAt,
	})
}

func (s *messageService) UpsertMessage(ctx context.Context, msg *Message) error {
	dbMsg := s.messageToDB(msg)
	return s.queries.UpsertMessage(ctx, db.UpsertMessageParams{
		ID:          dbMsg.ID,
		UserLocalID: dbMsg.UserLocalID,
		ThreadID:    dbMsg.ThreadID,
		SenderID:    dbMsg.SenderID,
		SenderName:  dbMsg.SenderName,
		IsSelf:      dbMsg.IsSelf,
		IsGroup:     dbMsg.IsGroup,
		Data:        dbMsg.Data,
		CreatedAt:   dbMsg.CreatedAt,
	})
}

func (s *messageService) UpdateMessage(ctx context.Context, msg *Message) error {
	return s.queries.UpdateMessage(ctx, db.UpdateMessageParams{
		Data:       msg.Data,
		SenderName: msg.SenderName,
		ID:         msg.ID,
	})
}

func (s *messageService) DeleteMessage(ctx context.Context, id string) error {
	return s.queries.DeleteMessage(ctx, id)
}

func (s *messageService) GetMessagesByThread(
	ctx context.Context,
	userLocalID, threadID string,
	isGroup int64,
) ([]*Message, error) {
	dbMsgs, err := s.queries.GetMessagesByThread(ctx, db.GetMessagesByThreadParams{
		UserLocalID: userLocalID,
		ThreadID:    threadID,
		IsGroup:     isGroup,
	})
	if err != nil {
		return nil, err
	}

	msgs := make([]*Message, len(dbMsgs))
	for i, dbMsg := range dbMsgs {
		msgs[i] = s.messageFromDB(dbMsg)
	}
	return msgs, nil
}
