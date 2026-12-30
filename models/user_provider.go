package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

// UserProvider excludes disabled and out-of-period accounts from authentication.
// Returning no user from Find also invalidates existing sessions on their next request.
type UserProvider struct {
	auth.ModelUsers[User]
}

func (UserProvider) Find(ctx context.Context, id string) (*User, error) {
	user, err := (auth.ModelUsers[User]{}).Find(ctx, id)
	return activeUser(user, err)
}

func (UserProvider) FindForLogin(ctx context.Context, login string) (*User, error) {
	user, err := (auth.ModelUsers[User]{}).FindForLogin(ctx, login)
	return activeUser(user, err)
}

func (UserProvider) FindByEmail(ctx context.Context, email string) (*User, error) {
	user, err := (auth.ModelUsers[User]{}).FindByEmail(ctx, email)
	return activeUser(user, err)
}

func activeUser(user *User, err error) (*User, error) {
	if err != nil || user == nil {
		return user, err
	}
	if !user.IsActiveAt(time.Now()) {
		return nil, nil
	}
	return user, nil
}
