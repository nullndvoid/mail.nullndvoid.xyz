package service

import (
	"context"
	"log"

	"codeberg.org/nullndvoid/mail/internal/db/store"
	"github.com/pkg/errors"
)

type Users struct {
	queries *store.Queries
}

func NewUsers(q *store.Queries) *Users {
	return &Users{q}
}

// Store the user into DB, update if needed. This is mostly a cache to ensure
// that mailboxes can be associated with the right sub.
func (u *Users) StoreLogin(c context.Context, sub string, username string, displayName string) error {
	if username == "" {
		username = sub
	}

	if displayName == "" {
		displayName = username
	}

	if _, err := u.queries.UpsertUser(c, store.UpsertUserParams{
		Sub:         sub,
		Username:    username,
		DisplayName: displayName,
	}); err != nil {
		return errors.Wrapf(err, "upsert user %q failed", sub)
	}

	return nil
}

func (u *Users) GetAll(c context.Context, sub string) ([]store.User, error) {
	if !u.isAdmin(c, sub) {
		return nil, ErrForbidden
	}

	return u.queries.ListUsers(c)
}

func (u *Users) isAdmin(c context.Context, sub string) bool {
	admin, err := u.queries.GetUser(c, sub)
	if err != nil {
		log.Printf("couldn't check if %q is an admin: %s", sub, err)

		return false
	}

	return Perm(admin.Permissions).Has(PermAdmin)
}
