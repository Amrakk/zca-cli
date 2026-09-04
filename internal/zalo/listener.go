package zalo

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"

	"github.com/amrakk/zcago/listener"
	"github.com/amrakk/zcago/model"

	"github.com/amrakk/zca-cli/internal/domain"
)

func (c *Client) Listen(ctx context.Context) (<-chan *domain.Message, error) {
	c.setListenerStatus(domain.ListenerConnecting)
	if c.api == nil {
		c.setListenerStatus(domain.ListenerOffline)
		return nil, errors.New("start listener: not authenticated")
	}
	if c.listener != nil {
		return nil, errors.New("start listener: already started")
	}
	ownID := c.api.GetOwnID()
	if ownID == "" {
		c.setListenerStatus(domain.ListenerOffline)
		return nil, errors.New("start listener: missing current user ID")
	}
	ln := c.api.Listener()
	if ln == nil {
		c.setListenerStatus(domain.ListenerOffline)
		return nil, errors.New("start listener: SDK returned no listener")
	}

	listenerCtx, cancel := context.WithCancel(ctx)
	if err := ln.Start(listenerCtx, true); err != nil {
		cancel()
		c.setListenerStatus(domain.ListenerOffline)
		return nil, fmt.Errorf("start listener: %w", err)
	}

	messages := make(chan *domain.Message, 64)
	c.listener = ln
	c.cancel = cancel
	c.listenerWG.Add(1)
	go c.consumeMessages(listenerCtx, ln, ownID, messages)
	c.listenerWG.Add(1)
	go c.requestHistory(listenerCtx, ln)

	slog.Info("Message listener started")
	return messages, nil
}

func (c *Client) requestHistory(ctx context.Context, ln listener.Listener) {
	defer c.listenerWG.Done()
	for _, threadType := range []model.ThreadType{model.ThreadTypeUser, model.ThreadTypeGroup} {
		requestCtx, cancel := context.WithTimeout(ctx, requestTimeout)
		err := ln.RequestOldMessages(requestCtx, threadType, nil)
		cancel()
		if err != nil && ctx.Err() == nil {
			slog.Warn("Failed to request old messages", "thread_type", threadType, "err", err)
		}
	}
}

func (c *Client) Stop() {
	if c.cancel != nil {
		c.cancel()
	}
	if c.listener != nil {
		c.listener.Stop()
	}
	c.listenerWG.Wait()
	c.cancel = nil
	c.listener = nil
	c.setListenerStatus(domain.ListenerOffline)
}

func (c *Client) consumeMessages(
	ctx context.Context,
	ln listener.Listener,
	ownID string,
	messages chan<- *domain.Message,
) {
	defer c.listenerWG.Done()
	defer close(messages)
	defer c.setListenerStatus(domain.ListenerOffline)

	for {
		select {
		case <-ctx.Done():
			return
		case _, ok := <-ln.Connected():
			if !ok {
				return
			}
			c.setListenerStatus(domain.ListenerConnected)
			slog.Info("Message listener connected")
		case info, ok := <-ln.Disconnected():
			if !ok {
				return
			}
			c.setListenerStatus(domain.ListenerDisconnected)
			slog.Warn("Message listener disconnected", "code", info.Code, "reason", info.Reason, "err", info.Err)
		case info, ok := <-ln.Closed():
			if !ok {
				return
			}
			c.setListenerStatus(domain.ListenerOffline)
			slog.Warn("Message listener closed", "code", info.Code, "reason", info.Reason, "err", info.Err)
			return
		case err, ok := <-ln.Error():
			if !ok {
				return
			}
			// Parser and protocol errors do not mean the socket disconnected.
			slog.Error("Message listener error", "err", errorChain(err))
		case message, ok := <-ln.Message():
			if !ok {
				return
			}
			c.emitMessage(ctx, messages, message, message.Type(), ownID)
		case oldMessages, ok := <-ln.OldMessages():
			if !ok {
				return
			}
			for _, message := range oldMessages.Messages {
				c.emitMessage(ctx, messages, message, oldMessages.ThreadType, ownID)
			}
		}
	}
}

func errorChain(err error) string {
	chain := make([]string, 0, 4)
	for err != nil {
		next := errors.Unwrap(err)
		message := err.Error()
		if next != nil {
			message = strings.TrimSuffix(message, ": "+next.Error())
		}
		chain = append(chain, message)
		err = next
	}
	return strings.Join(chain, " <- ")
}

func (c *Client) emitMessage(
	ctx context.Context,
	messages chan<- *domain.Message,
	sdkMessage model.Message,
	threadType model.ThreadType,
	ownID string,
) {
	message, err := messageFromSDK(sdkMessage, threadType, ownID)
	if err != nil {
		slog.Error("Failed to map message", "err", err)
		return
	}
	select {
	case messages <- message:
	case <-ctx.Done():
	}
}

func messageFromSDK(sdkMessage model.Message, threadType model.ThreadType, ownID string) (*domain.Message, error) {
	domainThreadType, err := threadTypeFromSDK(threadType)
	if err != nil {
		return nil, err
	}
	data, err := sdkMessageData(sdkMessage)
	if err != nil {
		return nil, err
	}
	messageID := data.MsgID
	if messageID == "" {
		messageID = data.CliMsgID
	}
	if messageID == "" {
		return nil, errors.New("message has no ID")
	}
	createdAt, err := strconv.ParseInt(data.TS, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("parse timestamp for message %s: %w", messageID, err)
	}

	threadID := sdkMessage.ThreadID()
	if threadType == model.ThreadTypeGroup {
		// zcago v0.3.0 wraps historical group messages as UserMessage.
		threadID = data.IDTo
	}
	if ownID == "" || threadID == "" {
		return nil, fmt.Errorf("message %s has missing account or thread ID", messageID)
	}

	message := domain.NewMessage(
		messageID,
		ownID,
		threadID,
		data.UIDFrom,
		data.DName,
		sdkMessage.IsSelf(),
		domainThreadType,
		createdAt,
	)
	message.Data = messageContent(data)
	return message, nil
}

func threadTypeFromSDK(threadType model.ThreadType) (domain.ThreadType, error) {
	switch threadType {
	case model.ThreadTypeUser:
		return domain.ThreadTypeUser, nil
	case model.ThreadTypeGroup:
		return domain.ThreadTypeGroup, nil
	default:
		return 0, fmt.Errorf("unsupported thread type %d", threadType)
	}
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
