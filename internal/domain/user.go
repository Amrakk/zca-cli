package domain

// User represents a user in the domain
type User struct {
	ID             string  `json:"id"`
	LocalID        string  `json:"local_id"`
	Name           string  `json:"name"`
	NameNormalized string  `json:"name_normalized"`
	Avatar         *string `json:"avatar"`
	PhoneNumber    *string `json:"phone_number"`
	Gender         *int64  `json:"gender"`
}

// NewUser creates a new User with normalized name
func NewUser(id, localID, name string) *User {
	return &User{
		ID:             id,
		LocalID:        localID,
		Name:           name,
		NameNormalized: normalizeName(name),
	}
}

// UpdateName updates the user's name and normalizes it
func (u *User) UpdateName(name string) {
	u.Name = name
	u.NameNormalized = normalizeName(name)
}

// SetAvatar sets the user's avatar
func (u *User) SetAvatar(avatar string) {
	u.Avatar = &avatar
}

// RemoveAvatar removes the user's avatar
func (u *User) RemoveAvatar() {
	u.Avatar = nil
}

// SetPhoneNumber sets the user's phone number
func (u *User) SetPhoneNumber(phone string) {
	u.PhoneNumber = &phone
}

// RemovePhoneNumber removes the user's phone number
func (u *User) RemovePhoneNumber() {
	u.PhoneNumber = nil
}

// SetGender sets the user's gender
func (u *User) SetGender(gender int64) {
	u.Gender = &gender
}

// RemoveGender removes the user's gender
func (u *User) RemoveGender() {
	u.Gender = nil
}
