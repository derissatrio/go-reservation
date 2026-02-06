package enum

import "reservation/pkg/errors"

type ReservationStatus string

const (
	StatusPending   ReservationStatus = "pending"
	StatusConfirmed ReservationStatus = "confirmed"
	StatusCompleted ReservationStatus = "completed"
	StatusCancelled ReservationStatus = "cancelled"
)

func ValidStatuses() []ReservationStatus {
	return []ReservationStatus{
		StatusPending,
		StatusConfirmed,
		StatusCompleted,
		StatusCancelled,
	}
}

func NewReservationStatus(status string) (ReservationStatus, error) {
	s := ReservationStatus(status)

	switch s {
	case StatusPending, StatusConfirmed, StatusCompleted, StatusCancelled:
		return s, nil
	default:
		return "", errors.StatusInvalid.Err()
	}
}

func (r ReservationStatus) String() string {
	return string(r)
}

func (r ReservationStatus) CanTransitionTo(newStatus ReservationStatus) error {
	if r == StatusCompleted || r == StatusCancelled {
		return errors.StatusTransition.Err()
	}

	allowedTransitions := map[ReservationStatus][]ReservationStatus{
		StatusPending:  {StatusConfirmed, StatusCancelled},
		StatusConfirmed: {StatusCompleted, StatusCancelled},
	}

	if allowed, exists := allowedTransitions[r]; exists {
		for _, allowedStatus := range allowed {
			if allowedStatus == newStatus {
				return nil
			}
		}
	}

	return errors.StatusTransition.Err()
}

func (r ReservationStatus) IsTerminal() bool {
	return r == StatusCompleted || r == StatusCancelled
}

func (r ReservationStatus) IsActive() bool {
	return r == StatusPending || r == StatusConfirmed
}

func (r ReservationStatus) Equals(other ReservationStatus) bool {
	return r == other
}
