package domain

import (
	"context"

	"github.com/amrakk/zca-cli/internal/db"
)

// localSessionService implements LocalSessionService
type localSessionService struct {
	queries db.Querier
}

// Private conversion methods for localSessionService
func (s *localSessionService) localSessionFromDB(dbSession db.LocalSession) *LocalSession {
	session := &LocalSession{
		ID:     dbSession.ID,
		UserID: dbSession.UserID,
	}

	if dbSession.Imei.Valid {
		session.Imei = &dbSession.Imei.String
	}
	if dbSession.Cookie.Valid {
		session.Cookie = &dbSession.Cookie.String
	}

	return session
}

func (s *localSessionService) localSessionToDB(domainSession *LocalSession) db.LocalSession {
	dbSession := db.LocalSession{
		ID:     domainSession.ID,
		UserID: domainSession.UserID,
	}

	if domainSession.Imei != nil {
		dbSession.Imei.String = *domainSession.Imei
		dbSession.Imei.Valid = true
	}
	if domainSession.Cookie != nil {
		dbSession.Cookie.String = *domainSession.Cookie
		dbSession.Cookie.Valid = true
	}

	return dbSession
}

// NewLocalSessionService creates a new local session service
func NewLocalSessionService(queries db.Querier) LocalSessionService {
	return &localSessionService{queries: queries}
}

func (s *localSessionService) GetLocalSession(ctx context.Context, id string) (*LocalSession, error) {
	dbSession, err := s.queries.GetLocalSession(ctx, id)
	if err != nil {
		return nil, err
	}
	return s.localSessionFromDB(dbSession), nil
}

func (s *localSessionService) CreateLocalSession(ctx context.Context, session *LocalSession) error {
	dbSession := s.localSessionToDB(session)
	return s.queries.CreateLocalSession(ctx, db.CreateLocalSessionParams{ //nolint:staticcheck
		ID:     dbSession.ID,
		UserID: dbSession.UserID,
		Imei:   dbSession.Imei,
		Cookie: dbSession.Cookie,
	})
}

func (s *localSessionService) UpdateLocalSession(ctx context.Context, session *LocalSession) error {
	dbSession := s.localSessionToDB(session)
	return s.queries.UpdateLocalSession(ctx, db.UpdateLocalSessionParams{
		Imei:   dbSession.Imei,
		Cookie: dbSession.Cookie,
		ID:     dbSession.ID,
	})
}

func (s *localSessionService) DeleteLocalSession(ctx context.Context, id string) error {
	return s.queries.DeleteLocalSession(ctx, id)
}

func (s *localSessionService) GetLocalSessionByUser(ctx context.Context, userID string) (*LocalSession, error) {
	dbSession, err := s.queries.GetLocalSessionByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	return s.localSessionFromDB(dbSession), nil
}
