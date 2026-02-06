package valueobject

import (
	"time"

	"reservation/pkg/errors"
)

type Timezone struct {
	Location *time.Location
}

func NewTimezone(tz string) (Timezone, error) {
	if tz == "" {
		return Timezone{Location: time.UTC}, nil
	}

	loc, err := time.LoadLocation(tz)
	if err != nil {
		return Timezone{}, errors.ValidationFailed.Msg("invalid timezone")
	}

	return Timezone{Location: loc}, nil
}

func (t Timezone) String() string {
	return t.Location.String()
}

func (t Timezone) GetLocation() *time.Location {
	return t.Location
}

func (t Timezone) Equals(other Timezone) bool {
	return t.Location.String() == other.Location.String()
}
