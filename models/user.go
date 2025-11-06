package models

import (
	"github.com/go-webauthn/webauthn/webauthn"
)

// User represents a user in the system
type User struct {
	ID          []byte                `json:"id"`
	Name        string                `json:"name"`
	DisplayName string                `json:"display_name"`
	Credentials []webauthn.Credential `json:"credentials"`
}

// WebAuthnID returns the user's ID
func (u User) WebAuthnID() []byte {
	return u.ID
}

// WebAuthnName returns the user's username
func (u User) WebAuthnName() string {
	return u.Name
}

// WebAuthnDisplayName returns the user's display name
func (u User) WebAuthnDisplayName() string {
	return u.DisplayName
}

// WebAuthnCredentials returns the user's credentials
func (u User) WebAuthnCredentials() []webauthn.Credential {
	return u.Credentials
}

// WebAuthnIcon returns the user's icon URL (optional)
func (u User) WebAuthnIcon() string {
	return ""
}

// AddCredential adds a new credential to the user
func (u *User) AddCredential(cred webauthn.Credential) {
	u.Credentials = append(u.Credentials, cred)
}

// UpdateCredential updates an existing credential
func (u *User) UpdateCredential(cred webauthn.Credential) {
	for i, c := range u.Credentials {
		if string(c.ID) == string(cred.ID) {
			u.Credentials[i] = cred
			return
		}
	}
}
