package valueobject

import (
	"time"

	"reservation/pkg/errors"
)

type ReservationDate struct {
	Value time.Time
}

func NewReservationDate(date time.Time) (ReservationDate, error) {
	if date.IsZero() {
		return ReservationDate{}, errors.ReservationDateInvalid.Err()
	}

	today := time.Now().UTC().Truncate(24 * time.Hour)
	reservationDate := date.UTC().Truncate(24 * time.Hour)

	if reservationDate.Before(today) {
		return ReservationDate{}, errors.ReservationDateInPast.Err()
	}

	return ReservationDate{Value: date.UTC()}, nil
}

func NewReservationDateFromString(dateStr string) (ReservationDate, error) {
	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return ReservationDate{}, errors.InvalidDateFormat.Err()
	}

	return NewReservationDate(date)
}

func (r ReservationDate) Time() time.Time {
	return r.Value
}

func (r ReservationDate) String() string {
	return r.Value.Format("2006-01-02")
}

func (r ReservationDate) Equals(other ReservationDate) bool {
	return r.Value.Equal(other.Value)
}

func (r ReservationDate) IsBefore(other ReservationDate) bool {
	return r.Value.Before(other.Value)
}

func (r ReservationDate) IsAfter(other ReservationDate) bool {
	return r.Value.After(other.Value)
}
