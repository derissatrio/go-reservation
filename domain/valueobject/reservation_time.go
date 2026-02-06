package valueobject

import (
	"strings"
	"time"

	"reservation/pkg/errors"
)

type ReservationTime struct {
	Value time.Time
}

func NewReservationTime(timeStr string) (ReservationTime, error) {
	if timeStr == "" {
		return ReservationTime{}, errors.ReservationTimeInvalid.Err()
	}

	if len(timeStr) != 5 || timeStr[2] != ':' {
		return ReservationTime{}, errors.ReservationTimeInvalid.Err()
	}

	t, err := time.Parse("15:04", timeStr)
	if err != nil {
		return ReservationTime{}, errors.ReservationTimeInvalid.Err()
	}

	return ReservationTime{Value: t}, nil
}

func NewReservationTimeFromTime(t time.Time) ReservationTime {
	return ReservationTime{Value: t}
}

func (r ReservationTime) Time() time.Time {
	return r.Value
}

func (r ReservationTime) String() string {
	return r.Value.Format("15:04")
}

func (r ReservationTime) Equals(other ReservationTime) bool {
	return r.Value.Format("15:04") == other.Value.Format("15:04")
}

func (r ReservationTime) IsBefore(other ReservationTime) bool {
	return r.Value.Before(other.Value)
}

func (r ReservationTime) IsAfter(other ReservationTime) bool {
	return r.Value.After(other.Value)
}

func (r ReservationTime) AddDuration(duration time.Duration) ReservationTime {
	return ReservationTime{Value: r.Value.Add(duration)}
}

func (r ReservationTime) Difference(other ReservationTime) time.Duration {
	return r.Value.Sub(other.Value)
}

func (r ReservationTime) ToMapKey() string {
	return strings.ReplaceAll(r.String(), ":", "")
}
