package auth

import "time"

type User struct {
	ID           string
	Name         string
	Email        string
	PasswordHash string
	IsActive     bool
	Roles        []string
}

type Principal struct {
	ID               string
	Name             string
	Email            string
	Roles            []string
	SessionID        string
	CSRFTokenHash    []byte
	SessionExpiresAt time.Time
}

type SessionResult struct {
	Principal Principal
	Token     string
	CSRFToken string
	ExpiresAt time.Time
}
