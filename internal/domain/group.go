package domain

// Group represents a group in the domain
type Group struct {
	ID             string  `json:"id"`
	LocalID        string  `json:"local_id"`
	Name           string  `json:"name"`
	NameNormalized string  `json:"name_normalized"`
	Avatar         *string `json:"avatar"`
}

// NewGroup creates a new Group with normalized name
func NewGroup(id, localID, name string) *Group {
	return &Group{
		ID:             id,
		LocalID:        localID,
		Name:           name,
		NameNormalized: normalizeName(name),
	}
}

// UpdateName updates the group's name and normalizes it
func (g *Group) UpdateName(name string) {
	g.Name = name
	g.NameNormalized = normalizeName(name)
}

// SetAvatar sets the group's avatar
func (g *Group) SetAvatar(avatar string) {
	g.Avatar = &avatar
}

// RemoveAvatar removes the group's avatar
func (g *Group) RemoveAvatar() {
	g.Avatar = nil
}
