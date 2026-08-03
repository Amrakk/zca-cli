package domain

// LocalSession represents a local session in the domain
type LocalSession struct {
	ID     string  `json:"id"`
	UserID string  `json:"user_id"`
	Imei   *string `json:"imei"`
	Cookie *string `json:"cookie"`
}

// NewLocalSession creates a new LocalSession
func NewLocalSession(id, userID string) *LocalSession {
	return &LocalSession{
		ID:     id,
		UserID: userID,
	}
}

// SetImei sets the IMEI
func (ls *LocalSession) SetImei(imei string) {
	ls.Imei = &imei
}

// ClearImei clears the IMEI
func (ls *LocalSession) ClearImei() {
	ls.Imei = nil
}

// SetCookie sets the cookie
func (ls *LocalSession) SetCookie(cookie string) {
	ls.Cookie = &cookie
}

// ClearCookie clears the cookie
func (ls *LocalSession) ClearCookie() {
	ls.Cookie = nil
}
