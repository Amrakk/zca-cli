package tui

import (
	"context"

	"github.com/amrakk/zca-cli/internal/domain"
)

type Backend interface {
	ListChats(context.Context) ([]*domain.Chat, error)
	ListMessages(context.Context, *domain.Chat) ([]*domain.Message, error)
	SendText(context.Context, *domain.Chat, string) error
	Status() domain.AppStatus
	StartContactSync(context.Context) bool
}

type Options struct {
	Keys            map[string][]string
	SidebarWidth    int
	WideLayoutWidth int
	Version         string
}

func New(ctx context.Context, backend Backend, options ...Options) Model {
	if ctx == nil {
		ctx = context.Background()
	}
	var opts Options
	if len(options) > 0 {
		opts = options[0]
	}
	if opts.WideLayoutWidth <= 0 {
		opts.WideLayoutWidth = wideLayoutWidth
	}
	model := Model{
		ctx: ctx, backend: backend, chatList: newChatList(), conversation: newConversation(), composer: newComposer(),
		footer: newFooter(opts.Version), help: newHelpOverlay(), keys: newKeyMap(opts.Keys), focused: focusChats,
		sidebarPreferred: opts.SidebarWidth, wideBreakpoint: opts.WideLayoutWidth,
	}
	model.chatList.SetLoading(backend != nil)
	model.applyTheme(true)
	return model
}
