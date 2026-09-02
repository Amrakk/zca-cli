package app

import (
	"context"
	"database/sql"
	"sync"

	"github.com/amrakk/zca-cli/internal/db"
	"github.com/amrakk/zca-cli/internal/domain"
)

type App struct {
	db             *sql.DB
	services       Services
	dataDir        string
	zalo           ZaloGateway
	listenerCancel context.CancelFunc
	listenerWG     sync.WaitGroup
	contactCancel  context.CancelFunc
	contactWG      sync.WaitGroup
	statusMu       sync.RWMutex
	contactStatus  domain.ContactSyncStatus
	contactError   string
	listenerError  string
}

type ZaloGateway interface {
	Authenticate(context.Context, string, string, func()) error
	Session(context.Context) (*domain.User, string, error)
	Contacts(context.Context) ([]*domain.User, []*domain.Group, error)
	OwnID() string
	SendText(context.Context, string, domain.ThreadType, string) (string, error)
	Listen(context.Context) (<-chan *domain.Message, error)
	ListenerStatus() domain.ListenerStatus
	Stop()
}

type Services struct {
	UserService         domain.UserService
	ConversationService domain.ConversationService
	MessageService      domain.MessageService
	GroupService        domain.GroupService
	LocalSessionService domain.LocalSessionService
}

func New(conn *sql.DB, dataDir string, zalo ZaloGateway) *App {
	queries := db.New(conn)

	return &App{
		db:            conn,
		dataDir:       dataDir,
		zalo:          zalo,
		services:      newServices(queries),
		contactStatus: domain.ContactSyncIdle,
	}
}

func (a *App) Status() domain.AppStatus {
	a.statusMu.RLock()
	defer a.statusMu.RUnlock()
	return domain.AppStatus{
		Listener:      a.zalo.ListenerStatus(),
		Contacts:      a.contactStatus,
		ListenerError: a.listenerError,
		ContactError:  a.contactError,
	}
}

func (a *App) setContactStatus(status domain.ContactSyncStatus, err error) {
	a.statusMu.Lock()
	defer a.statusMu.Unlock()
	a.contactStatus = status
	a.contactError = ""
	if err != nil {
		a.contactError = err.Error()
	}
}

func (a *App) setListenerError(err error) {
	a.statusMu.Lock()
	defer a.statusMu.Unlock()
	a.listenerError = ""
	if err != nil {
		a.listenerError = err.Error()
	}
}

func newServices(queries db.Querier) Services {
	return Services{
		UserService:         domain.NewUserService(queries),
		ConversationService: domain.NewConversationService(queries),
		MessageService:      domain.NewMessageService(queries),
		GroupService:        domain.NewGroupService(queries),
		LocalSessionService: domain.NewLocalSessionService(queries),
	}
}

func (a *App) withTx(ctx context.Context, run func(Services) error) error {
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if err := run(newServices(db.New(tx))); err != nil {
		return err
	}
	return tx.Commit()
}

func (a *App) Close() error {
	a.statusMu.RLock()
	contactCancel := a.contactCancel
	a.statusMu.RUnlock()
	if contactCancel != nil {
		contactCancel()
	}
	a.stopListener()
	a.contactWG.Wait()
	return a.db.Close()
}
