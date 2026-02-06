package service

import (
	"testing"

	"reservation/domain/entity"
	"reservation/domain/valueobject"
	"reservation/pkg/errors"
	"reservation/test/testdata"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReservationPolicy_ValidateBusinessHours(t *testing.T) {
	validTime, _ := valueobject.NewReservationTime("10:00")
	endTime, _ := valueobject.NewReservationTime("17:00")

	policy := NewReservationPolicy()

	tests := []struct {
		name            string
		reservationTime valueobject.ReservationTime
		resourceType    *entity.ResourceType
		wantError       bool
		errorCheck      func(t *testing.T, err error)
	}{
		{
			name:            "valid - within business hours",
			reservationTime: validTime,
			resourceType:    testdata.ResourceType(),
			wantError:       false,
		},
		{
			name:            "invalid - before business hours",
			reservationTime: testdata.BeforeBusinessHoursTime(),
			resourceType:    testdata.ResourceType(),
			wantError:       true,
			errorCheck: func(t *testing.T, err error) {
				assert.True(t, errors.Is(err, errors.OutsideBusinessHours))
			},
		},
		{
			name:            "invalid - after business hours",
			reservationTime: testdata.AfterBusinessHoursTime(),
			resourceType:    testdata.ResourceType(),
			wantError:       true,
			errorCheck: func(t *testing.T, err error) {
				assert.True(t, errors.Is(err, errors.OutsideBusinessHours))
			},
		},
		{
			name:            "invalid - exactly at closing time",
			reservationTime: endTime,
			resourceType:    testdata.ResourceType(),
			wantError:       true,
			errorCheck: func(t *testing.T, err error) {
				assert.True(t, errors.Is(err, errors.OutsideBusinessHours))
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := policy.ValidateBusinessHours(tt.reservationTime, tt.resourceType)

			if tt.wantError {
				require.Error(t, err)
				tt.errorCheck(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestReservationPolicy_CanCancel(t *testing.T) {
	userID := testdata.UserID()
	resourceTypeID := testdata.ResourceTypeID()
	reservationDate := testdata.ReservationDate()
	reservationTime := testdata.ReservationTime()

	validReservation, _ := entity.ReconstructReservation(
		"550e8400-e29b-41d4-a716-446655440001",
		userID,
		resourceTypeID,
		reservationDate,
		reservationTime,
		"pending",
		"",
		0,
		testdata.Reservation().CreatedAt,
		testdata.Reservation().UpdatedAt,
	)

	policy := NewReservationPolicy()

	tests := []struct {
		name         string
		reservation  *entity.Reservation
		resourceType *entity.ResourceType
		wantError    bool
		errorCheck   func(t *testing.T, err error)
	}{
		{
			name:         "valid - can cancel pending reservation",
			reservation:  validReservation,
			resourceType: testdata.ResourceType(),
			wantError:    false,
		},
		{
			name:         "invalid - already cancelled",
			reservation:  testdata.CancelledReservation(),
			resourceType: testdata.ResourceType(),
			wantError:    true,
			errorCheck: func(t *testing.T, err error) {
				assert.True(t, errors.Is(err, errors.ReservationAlreadyCancelled))
			},
		},
		{
			name:         "invalid - already completed",
			reservation:  testdata.CompletedReservation(),
			resourceType: testdata.ResourceType(),
			wantError:    true,
			errorCheck: func(t *testing.T, err error) {
				assert.True(t, errors.Is(err, errors.CannotCancelCompleted))
			},
		},
		{
			name:         "invalid - cancellation deadline passed",
			reservation:  testdata.PastDeadlineReservation(),
			resourceType: testdata.ResourceType(),
			wantError:    true,
			errorCheck: func(t *testing.T, err error) {
				assert.True(t, errors.Is(err, errors.CancellationDeadlinePassed))
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := policy.CanCancel(tt.reservation, tt.resourceType)

			if tt.wantError {
				require.Error(t, err)
				tt.errorCheck(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
