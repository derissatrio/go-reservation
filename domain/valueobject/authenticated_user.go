package valueobject

import "reservation/pkg/errors"

type AuthenticatedUser struct {
	UserID ID
	Name   string
	Email  string
}

func NewAuthenticatedUser(userID string, name string, email string) (AuthenticatedUser, error) {
	ID, err := ParseID(userID)
	if err != nil {
		return AuthenticatedUser{}, errors.Unauthorized.Err()
	}
	return AuthenticatedUser{
		UserID: ID,
		Name:   name,
		Email:  email,
	}, nil
}
