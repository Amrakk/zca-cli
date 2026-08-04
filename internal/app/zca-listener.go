package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/amrakk/zca-cli/internal/domain"
)

func (a *App) StartListener(ctx context.Context) error {
	if a.listenerCancel != nil {
		return errors.New("start listener: already started")
	}
	listenerCtx, cancel := context.WithCancel(ctx)
	messages, err := a.zalo.Listen(listenerCtx)
	if err != nil {
		cancel()
		a.setListenerError(err)
		return err
	}
	a.setListenerError(nil)

	a.listenerCancel = cancel
	a.listenerWG.Add(1)
	go a.consumeMessages(listenerCtx, messages)
	return nil
}

func (a *App) stopListener() {
	if a.listenerCancel != nil {
		a.listenerCancel()
	}
	a.zalo.Stop()
	a.listenerWG.Wait()
	a.listenerCancel = nil
}

func (a *App) consumeMessages(ctx context.Context, messages <-chan *domain.Message) {
	defer a.listenerWG.Done()
	for {
		select {
		case <-ctx.Done():
			return
		case message, ok := <-messages:
			if !ok {
				return
			}
			if err := a.persistDomainMessage(ctx, message); err != nil {
				slog.Error("Failed to persist message", "err", err)
			}
		}
	}
}

func (a *App) persistDomainMessage(ctx context.Context, message *domain.Message) error {
	if message == nil {
		return errors.New("save message: message is nil")
	}
	if !message.ThreadType.IsValid() {
		return fmt.Errorf("unsupported thread type %d", message.ThreadType)
	}
	conversation := domain.NewConversation(
		fmt.Sprintf("%s:%d:%s", message.UserLocalID, message.ThreadType, message.ThreadID),
		message.UserLocalID,
		message.ThreadID,
		message.ThreadType,
	)
	conversation.UpdateLastMessage(message.ID)
	conversation.UpdateLastInteraction(message.CreatedAt)

	return a.withTx(ctx, func(services Services) error {
		if err := services.MessageService.UpsertMessage(ctx, message); err != nil {
			return fmt.Errorf("save message %s: %w", message.ID, err)
		}
		if err := services.ConversationService.UpsertConversation(ctx, conversation); err != nil {
			return fmt.Errorf("save conversation for message %s: %w", message.ID, err)
		}
		return nil
	})
}
