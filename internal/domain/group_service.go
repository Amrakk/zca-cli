package domain

import (
	"context"

	"github.com/amrakk/zca-cli/internal/db"
)

// groupService implements GroupService
type groupService struct {
	queries db.Querier
}

// Private conversion methods for groupService
func (s *groupService) groupFromDB(dbGroup db.Group) *Group {
	group := &Group{
		ID:             dbGroup.ID,
		LocalID:        dbGroup.LocalID,
		Name:           dbGroup.Name,
		NameNormalized: dbGroup.NameNormalized,
	}

	if dbGroup.Avatar.Valid {
		group.Avatar = &dbGroup.Avatar.String
	}

	return group
}

func (s *groupService) groupToDB(domainGroup *Group) db.Group {
	dbGroup := db.Group{
		ID:             domainGroup.ID,
		LocalID:        domainGroup.LocalID,
		Name:           domainGroup.Name,
		NameNormalized: domainGroup.NameNormalized,
	}

	if domainGroup.Avatar != nil {
		dbGroup.Avatar.String = *domainGroup.Avatar
		dbGroup.Avatar.Valid = true
	}

	return dbGroup
}

// NewGroupService creates a new group service
func NewGroupService(queries db.Querier) GroupService {
	return &groupService{queries: queries}
}

func (s *groupService) GetGroup(ctx context.Context, id string) (*Group, error) {
	dbGroup, err := s.queries.GetGroup(ctx, id)
	if err != nil {
		return nil, err
	}
	return s.groupFromDB(dbGroup), nil
}

func (s *groupService) CreateGroup(ctx context.Context, group *Group) error {
	dbGroup := s.groupToDB(group)
	return s.queries.CreateGroup(ctx, db.CreateGroupParams{ //nolint:staticcheck
		ID:             dbGroup.ID,
		LocalID:        dbGroup.LocalID,
		Name:           dbGroup.Name,
		NameNormalized: dbGroup.NameNormalized,
		Avatar:         dbGroup.Avatar,
	})
}

func (s *groupService) UpsertGroup(ctx context.Context, group *Group) error {
	dbGroup := s.groupToDB(group)
	return s.queries.UpsertGroup(ctx, db.UpsertGroupParams{
		ID:             dbGroup.ID,
		LocalID:        dbGroup.LocalID,
		Name:           dbGroup.Name,
		NameNormalized: dbGroup.NameNormalized,
		Avatar:         dbGroup.Avatar,
	})
}

func (s *groupService) UpdateGroup(ctx context.Context, group *Group) error {
	dbGroup := s.groupToDB(group)
	return s.queries.UpdateGroup(ctx, db.UpdateGroupParams{
		Name:           dbGroup.Name,
		NameNormalized: dbGroup.NameNormalized,
		Avatar:         dbGroup.Avatar,
		ID:             dbGroup.ID,
	})
}

func (s *groupService) DeleteGroup(ctx context.Context, id string) error {
	return s.queries.DeleteGroup(ctx, id)
}
