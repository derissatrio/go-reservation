package valueobject

import (
	"regexp"

	"reservation/pkg/errors"
)

type Email struct {
	Value string
}

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)

func NewEmail(email string) (Email, error) {
	if email == "" {
		return Email{}, errors.ValidationFailed.Msg("email is required")
	}

	if !emailRegex.MatchString(email) {
		return Email{}, errors.ValidationFailed.Msg("invalid email format")
	}

	return Email{Value: email}, nil
}

func (e Email) String() string {
	return e.Value
}

func (e Email) Equals(other Email) bool {
	return e.Value == other.Value
}
