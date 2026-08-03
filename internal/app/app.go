package app

import (
	"database/sql"

	"github.com/amrakk/zca-cli/internal/db"
	"github.com/amrakk/zca-cli/internal/domain"
)

type App struct {
	db       *sql.DB
	services Services
}

type Services struct {
	UserService         domain.UserService
	ConversationService domain.ConversationService
	MessageService      domain.MessageService
	GroupService        domain.GroupService
	LocalSessionService domain.LocalSessionService
}

func New(conn *sql.DB) *App {
	queries := db.New(conn)

	return &App{
		db: conn,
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
