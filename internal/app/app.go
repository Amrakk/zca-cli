package app

import (
	"context"
	"database/sql"
	"net/http"
	"sync"

	"github.com/amrakk/zcago"
	"github.com/amrakk/zcago/listener"

	"github.com/amrakk/zca-cli/internal/db"
	"github.com/amrakk/zca-cli/internal/domain"
)

type App struct {
	db         *sql.DB
	services   Services
	dataDir    string
	zalo       zcago.Zalo
	api        zcago.API
	cookieJar  *detailedCookieJar
	listener   listener.Listener
	cancel     context.CancelFunc
	listenerWG sync.WaitGroup
}

type Services struct {
	UserService         domain.UserService
	ConversationService domain.ConversationService
	MessageService      domain.MessageService
	GroupService        domain.GroupService
	LocalSessionService domain.LocalSessionService
}

func New(conn *sql.DB, dataDir string) *App {
	queries := db.New(conn)
	jar := newDetailedCookieJar()
	client := &http.Client{Jar: jar}

	return &App{
		db:        conn,
		dataDir:   dataDir,
		zalo:      zcago.NewZalo(zcago.WithSelfListen(true), zcago.WithHTTPClient(client)),
		cookieJar: jar,
		services:  newServices(queries),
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
	a.stopListener()
	return a.db.Close()
}
