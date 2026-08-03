package domain

import (
	"context"

	"github.com/amrakk/zca-cli/internal/db"
)

// userService implements UserService
type userService struct {
	queries db.Querier
}

// Private conversion methods for userService
func (s *userService) userFromDB(dbUser db.User) *User {
	user := &User{
		ID:             dbUser.ID,
		LocalID:        dbUser.LocalID,
		Name:           dbUser.Name,
		NameNormalized: dbUser.NameNormalized,
	}

	if dbUser.Avatar.Valid {
		user.Avatar = &dbUser.Avatar.String
	}
	if dbUser.PhoneNumber.Valid {
		user.PhoneNumber = &dbUser.PhoneNumber.String
	}
	if dbUser.Gender.Valid {
		user.Gender = &dbUser.Gender.Int64
	}

	return user
}

func (s *userService) userToDB(domainUser *User) db.User {
	dbUser := db.User{
		ID:             domainUser.ID,
		LocalID:        domainUser.LocalID,
		Name:           domainUser.Name,
		NameNormalized: domainUser.NameNormalized,
	}

	if domainUser.Avatar != nil {
		dbUser.Avatar.String = *domainUser.Avatar
		dbUser.Avatar.Valid = true
	}
	if domainUser.PhoneNumber != nil {
		dbUser.PhoneNumber.String = *domainUser.PhoneNumber
		dbUser.PhoneNumber.Valid = true
	}
	if domainUser.Gender != nil {
		dbUser.Gender.Int64 = *domainUser.Gender
		dbUser.Gender.Valid = true
	}

	return dbUser
}

// NewUserService creates a new user service
func NewUserService(queries db.Querier) UserService {
	return &userService{queries: queries}
}

func (s *userService) GetUser(ctx context.Context, id string) (*User, error) {
	dbUser, err := s.queries.GetUser(ctx, id)
	if err != nil {
		return nil, err
	}
	return s.userFromDB(dbUser), nil
}

func (s *userService) CreateUser(ctx context.Context, user *User) error {
	dbUser := s.userToDB(user)
	return s.queries.CreateUser(ctx, db.CreateUserParams{ //nolint:staticcheck
		ID:             dbUser.ID,
		LocalID:        dbUser.LocalID,
		Name:           dbUser.Name,
		NameNormalized: dbUser.NameNormalized,
		Avatar:         dbUser.Avatar,
		PhoneNumber:    dbUser.PhoneNumber,
		Gender:         dbUser.Gender,
	})
}

func (s *userService) UpsertUser(ctx context.Context, user *User) error {
	dbUser := s.userToDB(user)
	return s.queries.UpsertUser(ctx, db.UpsertUserParams{
		ID:             dbUser.ID,
		LocalID:        dbUser.LocalID,
		Name:           dbUser.Name,
		NameNormalized: dbUser.NameNormalized,
		Avatar:         dbUser.Avatar,
		PhoneNumber:    dbUser.PhoneNumber,
		Gender:         dbUser.Gender,
	})
}

func (s *userService) UpdateUser(ctx context.Context, user *User) error {
	dbUser := s.userToDB(user)
	return s.queries.UpdateUser(ctx, db.UpdateUserParams{
		Name:           dbUser.Name,
		NameNormalized: dbUser.NameNormalized,
		Avatar:         dbUser.Avatar,
		PhoneNumber:    dbUser.PhoneNumber,
		Gender:         dbUser.Gender,
		ID:             dbUser.ID,
	})
}

func (s *userService) DeleteUser(ctx context.Context, id string) error {
	return s.queries.DeleteUser(ctx, id)
}
