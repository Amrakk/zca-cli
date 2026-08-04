package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"

	"github.com/amrakk/zcago/listener"
	"github.com/amrakk/zcago/model"

	"github.com/amrakk/zca-cli/internal/domain"
)

func (a *App) StartListener(ctx context.Context) error {
	if a.api == nil {
		return errors.New("start listener: not authenticated")
	}
	if a.listener != nil {
		return errors.New("start listener: already started")
	}
	if a.api.GetOwnID() == "" {
		return errors.New("start listener: missing current user ID")
	}

	ln := a.api.Listener()
	if ln == nil {
		return errors.New("start listener: SDK returned no listener")
	}
	listenerCtx, cancel := context.WithCancel(ctx)
	a.listener = ln
	a.cancel = cancel
	a.listenerWG.Add(1)
	go a.consumeMessages(listenerCtx, ln, a.api.GetOwnID())

	if err := ln.Start(listenerCtx, true); err != nil {
		a.stopListener()
		return fmt.Errorf("start listener: %w", err)
	}
	for _, threadType := range []model.ThreadType{model.ThreadTypeUser, model.ThreadTypeGroup} {
		if err := ln.RequestOldMessages(listenerCtx, threadType, nil); err != nil {
			a.stopListener()
			return fmt.Errorf("request old messages for thread type %d: %w", threadType, err)
		}
	}

	slog.Info("Message listener started")
	return nil
}

func (a *App) stopListener() {
	if a.cancel != nil {
		a.cancel()
	}
	if a.listener != nil {
		a.listener.Stop()
	}
	a.listenerWG.Wait()
	a.cancel = nil
	a.listener = nil
}

func (a *App) consumeMessages(ctx context.Context, ln listener.Listener, ownID string) {
	defer a.listenerWG.Done()

	for {
		select {
		case <-ctx.Done():
			return
		case _, ok := <-ln.Connected():
			if !ok {
				return
			}
			slog.Info("Message listener connected")
		case info, ok := <-ln.Disconnected():
			if !ok {
				return
			}
			slog.Warn("Message listener disconnected", "code", info.Code, "reason", info.Reason, "err", info.Err)
		case info, ok := <-ln.Closed():
			if !ok {
				return
			}
			slog.Warn("Message listener closed", "code", info.Code, "reason", info.Reason, "err", info.Err)
			return
		case err, ok := <-ln.Error():
			if !ok {
				return
			}
			slog.Error("Message listener error", "err", err)
		case message, ok := <-ln.Message():
			if !ok {
				return
			}
			if err := a.persistMessage(ctx, message, message.Type(), ownID); err != nil {
				slog.Error("Failed to persist message", "err", err)
			}
		case oldMessages, ok := <-ln.OldMessages():
			if !ok {
				return
			}
			for _, message := range oldMessages.Messages {
				if err := a.persistMessage(ctx, message, oldMessages.ThreadType, ownID); err != nil {
					slog.Error("Failed to persist old message", "err", err)
				}
			}
		}
	}
}

func (a *App) persistMessage(
	ctx context.Context,
	sdkMessage model.Message,
	threadType model.ThreadType,
	ownID string,
) error {
	if threadType != model.ThreadTypeUser && threadType != model.ThreadTypeGroup {
		return fmt.Errorf("unsupported thread type %d", threadType)
	}

	data, err := sdkMessageData(sdkMessage)
	if err != nil {
		return err
	}
	messageID := data.MsgID
	if messageID == "" {
		messageID = data.CliMsgID
	}
	if messageID == "" {
		return errors.New("message has no ID")
	}
	createdAt, err := strconv.ParseInt(data.TS, 10, 64)
	if err != nil {
		return fmt.Errorf("parse timestamp for message %s: %w", messageID, err)
	}

	threadID := sdkMessage.ThreadID()
	if threadType == model.ThreadTypeGroup {
		// zcago v0.3.0 wraps historical group messages as UserMessage.
		threadID = data.IDTo
	}
	if ownID == "" || threadID == "" {
		return fmt.Errorf("message %s has missing account or thread ID", messageID)
	}

	typeID := int64(threadType)
	message := domain.NewMessage(
		messageID,
		ownID,
		threadID,
		data.UIDFrom,
		data.DName,
		sdkMessage.IsSelf(),
		typeID,
		createdAt,
	)
	message.SetData(messageContent(data))
	return a.persistDomainMessage(ctx, message, threadType)
}

func (a *App) persistDomainMessage(ctx context.Context, message *domain.Message, threadType model.ThreadType) error {
	conversation := domain.NewConversation(
		fmt.Sprintf("%s:%d:%s", message.UserLocalID, threadType, message.ThreadID),
		message.UserLocalID,
		message.ThreadID,
		int64(threadType),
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

func sdkMessageData(message model.Message) (model.TMessage, error) {
	switch message := message.(type) {
	case model.UserMessage:
		return message.Data, nil
	case model.GroupMessage:
		return message.Data.TMessage, nil
	default:
		return model.TMessage{}, fmt.Errorf("unsupported message type %T", message)
	}
}

func messageContent(message model.TMessage) string {
	switch {
	case message.Content.String != nil:
		return *message.Content.String
	case message.Content.Attachment != nil && message.Content.Attachment.Title != "":
		return "[Attachment] " + message.Content.Attachment.Title
	case message.Content.Attachment != nil:
		return "[Attachment]"
	case len(message.Content.DeletedContent) > 0:
		return "[Deleted message]"
	case message.MsgType != "":
		return "[" + message.MsgType + "]"
	default:
		return "[Message]"
	}
}
