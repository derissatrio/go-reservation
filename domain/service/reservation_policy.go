package service

import (
	"time"

	"reservation/domain/enum"
	"reservation/domain/entity"
	"reservation/domain/valueobject"
	"reservation/pkg/errors"
)

type ReservationPolicyInterface interface {
	ValidateBusinessHours(reservationTime valueobject.ReservationTime, resourceType *entity.ResourceType) error
	CanCancel(reservation *entity.Reservation, resourceType *entity.ResourceType) error
}

type ReservationPolicy struct{}

func NewReservationPolicy() *ReservationPolicy {
	return &ReservationPolicy{}
}

func (p *ReservationPolicy) ValidateBusinessHours(
	reservationTime valueobject.ReservationTime,
	resourceType *entity.ResourceType,
) error {
	resTime := reservationTime.Time()
	startTime := resourceType.BusinessHoursStart
	endTime := resourceType.BusinessHoursEnd

	resDate := time.Date(0, 0, 0, resTime.Hour(), resTime.Minute(), 0, 0, time.UTC)
	startDate := time.Date(0, 0, 0, startTime.Hour(), startTime.Minute(), 0, 0, time.UTC)
	endDate := time.Date(0, 0, 0, endTime.Hour(), endTime.Minute(), 0, 0, time.UTC)

	if resDate.Before(startDate) || resDate.After(endDate) || resDate.Equal(endDate) {
		return errors.OutsideBusinessHours.Err()
	}

	return nil
}

func (p *ReservationPolicy) CanCancel(
	reservation *entity.Reservation,
	resourceType *entity.ResourceType,
) error {
	if reservation.Status == enum.StatusCancelled {
		return errors.ReservationAlreadyCancelled.Err()
	}

	if reservation.Status == enum.StatusCompleted {
		return errors.CannotCancelCompleted.Err()
	}

	deadlineHours := resourceType.CancellationDeadlineHours
	resTime := reservation.ReservationTime.Time()

	// Calculate deadline: reservation date + reservation time duration - deadline hours
	timeDuration := time.Duration(resTime.Hour())*time.Hour + time.Duration(resTime.Minute())*time.Minute
	deadline := reservation.ReservationDate.Time().Add(timeDuration).Add(-time.Duration(deadlineHours) * time.Hour)

	if time.Now().UTC().After(deadline) {
		return errors.CancellationDeadlinePassed.Err()
	}

	return nil
}
