package app

import (
	"database/sql"
	"net/http"

	"github.com/amrakk/zcago"

	"github.com/amrakk/zca-cli/internal/db"
	"github.com/amrakk/zca-cli/internal/domain"
)

type App struct {
	db        *sql.DB
	services  Services
	dataDir   string
	zalo      zcago.Zalo
	api       zcago.API
	cookieJar *detailedCookieJar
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
	client := *http.DefaultClient
	client.Jar = jar

	return &App{
		db:        conn,
		dataDir:   dataDir,
		zalo:      zcago.NewZalo(zcago.WithHTTPClient(&client)),
		cookieJar: jar,
		services: Services{
			UserService:         domain.NewUserService(queries),
			ConversationService: domain.NewConversationService(queries),
			MessageService:      domain.NewMessageService(queries),
			GroupService:        domain.NewGroupService(queries),
			LocalSessionService: domain.NewLocalSessionService(queries),
		},
	}
}

func (a *App) Close() error {
	return a.db.Close()
}
