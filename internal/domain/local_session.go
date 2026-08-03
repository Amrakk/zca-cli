package domain

// LocalSession represents a local session in the domain
type LocalSession struct {
	ID          string `json:"id"`
	UserID      string `json:"user_id"`
	Credentials string `json:"credentials"`
	UpdatedAt   int64  `json:"updated_at"`
}

// NewLocalSession creates a new LocalSession
func NewLocalSession(id, userID, credentials string, updatedAt int64) *LocalSession {
	return &LocalSession{
		ID:          id,
		UserID:      userID,
		Credentials: credentials,
		UpdatedAt:   updatedAt,
	}
}

// UpdateCredentials replaces the serialized SDK credentials.
func (ls *LocalSession) UpdateCredentials(credentials string, updatedAt int64) {
	ls.Credentials = credentials
	ls.UpdatedAt = updatedAt
}
