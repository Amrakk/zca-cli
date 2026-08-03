package domain

import (
	"context"

	"github.com/amrakk/zca-cli/internal/db"
)

// conversationService implements ConversationService
type conversationService struct {
	queries db.Querier
}

// Private conversion methods for conversationService
func (s *conversationService) conversationFromDB(dbConv db.Conversation) *Conversation {
	conv := &Conversation{
		ID:              dbConv.ID,
		UserLocalID:     dbConv.UserLocalID,
		ThreadID:        dbConv.ThreadID,
		ThreadType:      dbConv.ThreadType,
		LastMessageID:   dbConv.LastMessageID,
		LastInteraction: dbConv.LastInteraction,
	}

	return conv
}

func (s *conversationService) conversationToDB(domainConv *Conversation) db.Conversation {
	dbConv := db.Conversation{
		ID:              domainConv.ID,
		UserLocalID:     domainConv.UserLocalID,
		ThreadID:        domainConv.ThreadID,
		ThreadType:      domainConv.ThreadType,
		LastMessageID:   domainConv.LastMessageID,
		LastInteraction: domainConv.LastInteraction,
	}

	return dbConv
}

// NewConversationService creates a new conversation service
func NewConversationService(queries db.Querier) ConversationService {
	return &conversationService{queries: queries}
}

func (s *conversationService) GetConversation(ctx context.Context, id string) (*Conversation, error) {
	dbConv, err := s.queries.GetConversation(ctx, id)
	if err != nil {
		return nil, err
	}
	return s.conversationFromDB(dbConv), nil
}

func (s *conversationService) CreateConversation(ctx context.Context, conv *Conversation) error {
	dbConv := s.conversationToDB(conv)
	return s.queries.CreateConversation(ctx, db.CreateConversationParams{ //nolint:staticcheck
		ID:              dbConv.ID,
		UserLocalID:     dbConv.UserLocalID,
		ThreadID:        dbConv.ThreadID,
		ThreadType:      dbConv.ThreadType,
		LastMessageID:   dbConv.LastMessageID,
		LastInteraction: dbConv.LastInteraction,
	})
}

func (s *conversationService) UpsertConversation(ctx context.Context, conv *Conversation) error {
	dbConv := s.conversationToDB(conv)
	return s.queries.UpsertConversation(ctx, db.UpsertConversationParams{
		ID:              dbConv.ID,
		UserLocalID:     dbConv.UserLocalID,
		ThreadID:        dbConv.ThreadID,
		ThreadType:      dbConv.ThreadType,
		LastMessageID:   dbConv.LastMessageID,
		LastInteraction: dbConv.LastInteraction,
	})
}

func (s *conversationService) UpdateConversation(ctx context.Context, conv *Conversation) error {
	return s.queries.UpdateConversation(ctx, db.UpdateConversationParams{
		LastMessageID:   conv.LastMessageID,
		LastInteraction: conv.LastInteraction,
		ID:              conv.ID,
	})
}

func (s *conversationService) DeleteConversation(ctx context.Context, id string) error {
	return s.queries.DeleteConversation(ctx, id)
}

func (s *conversationService) GetConversationsByUser(ctx context.Context, userLocalID string) ([]*Conversation, error) {
	dbConvs, err := s.queries.GetConversationsByUser(ctx, userLocalID)
	if err != nil {
		return nil, err
	}

	convs := make([]*Conversation, len(dbConvs))
	for i, dbConv := range dbConvs {
		convs[i] = s.conversationFromDB(dbConv)
	}
	return convs, nil
}

func (s *conversationService) GetChatsByUser(ctx context.Context, userLocalID string) ([]*Chat, error) {
	rows, err := s.queries.GetChatsByUser(ctx, userLocalID)
	if err != nil {
		return nil, err
	}

	chats := make([]*Chat, len(rows))
	for i, row := range rows {
		chats[i] = &Chat{
			ID:              row.ID,
			UserLocalID:     row.UserLocalID,
			ThreadID:        row.ThreadID,
			ThreadType:      row.ThreadType,
			Name:            row.Name,
			LastMessage:     row.LastMessage,
			LastInteraction: row.LastInteraction,
		}
	}
	return chats, nil
}
