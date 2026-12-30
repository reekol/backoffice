package models

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/auth"
)

type User struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Password        string     `json:"-"`
	RememberToken   *string    `json:"-"`
	Active          bool       `json:"active"`
	ActiveFrom      *time.Time `json:"active_from"`
	ActiveTo        *time.Time `json:"active_to"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

var _ auth.Authenticatable = User{}

func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

func (u User) AuthPassword() string {
	return u.Password
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}
	return *u.RememberToken
}

// IsActiveAt reports whether the account is enabled at the supplied time.
// Missing boundaries leave that side of the activation period open.
func (u User) IsActiveAt(at time.Time) bool {
	if !u.Active {
		return false
	}
	if u.ActiveFrom != nil && at.Before(*u.ActiveFrom) {
		return false
	}
	if u.ActiveTo != nil && at.After(*u.ActiveTo) {
		return false
	}
	return true
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}
