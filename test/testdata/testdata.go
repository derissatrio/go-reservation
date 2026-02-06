package testdata

import (
	"time"

	"reservation/application/dto"
	"reservation/domain/entity"
	"reservation/domain/valueobject"
)

// AuthenticatedUser returns a test authenticated user
func AuthenticatedUser() valueobject.AuthenticatedUser {
	userID, _ := valueobject.ParseID("550e8400-e29b-41d4-a716-446655440000")
	return valueobject.AuthenticatedUser{
		UserID: userID,
		Name:   "Test User",
		Email:  "test@example.com",
	}
}

// ValidReservationRequest returns a valid create reservation request
func ValidReservationRequest() *dto.CreateReservationRequest {
	return &dto.CreateReservationRequest{
		ResourceTypeID:  1,
		ReservationDate: time.Now().Add(48 * time.Hour).Format("2006-01-02"),
		ReservationTime: "10:00",
		CustomerNotes:   "Test notes",
	}
}

// InvalidReservationRequest returns an invalid create reservation request
func InvalidReservationRequest() *dto.CreateReservationRequest {
	return &dto.CreateReservationRequest{
		ResourceTypeID:  0, // invalid: must be >= 1
		ReservationDate: "",
		ReservationTime: "",
		CustomerNotes:   "",
	}
}

// ResourceType returns a test resource type
func ResourceType() *entity.ResourceType {
	rt, _ := entity.ReconstructResourceType(
		1,
		"Meeting Room",
		"09:00",
		"17:00",
		24,
		24,
		30,
		true,
	)
	return rt
}

// InactiveResourceType returns an inactive resource type
func InactiveResourceType() *entity.ResourceType {
	rt, _ := entity.ReconstructResourceType(
		2,
		"Inactive Room",
		"09:00",
		"17:00",
		24,
		24,
		30,
		false,
	)
	return rt
}

// Reservation returns a test reservation entity
func Reservation() *entity.Reservation {
	userID, _ := valueobject.ParseID("550e8400-e29b-41d4-a716-446655440000")
	resourceTypeID, _ := valueobject.NewResourceTypeID(1)
	reservationDate, _ := valueobject.NewReservationDate(time.Now().Add(48 * time.Hour))
	reservationTime, _ := valueobject.NewReservationTime("10:00")

	res, _ := entity.ReconstructReservation(
		"550e8400-e29b-41d4-a716-446655440001",
		userID,
		resourceTypeID,
		reservationDate,
		reservationTime,
		"pending",
		"Test notes",
		0,
		time.Now(),
		time.Now(),
	)
	return res
}

// CancelledReservation returns a cancelled reservation
func CancelledReservation() *entity.Reservation {
	userID, _ := valueobject.ParseID("550e8400-e29b-41d4-a716-446655440000")
	resourceTypeID, _ := valueobject.NewResourceTypeID(1)
	reservationDate, _ := valueobject.NewReservationDate(time.Now().Add(48 * time.Hour))
	reservationTime, _ := valueobject.NewReservationTime("10:00")

	res, _ := entity.ReconstructReservation(
		"550e8400-e29b-41d4-a716-446655440002",
		userID,
		resourceTypeID,
		reservationDate,
		reservationTime,
		"cancelled",
		"Test notes",
		0,
		time.Now(),
		time.Now(),
	)
	return res
}

// CompletedReservation returns a completed reservation
func CompletedReservation() *entity.Reservation {
	userID, _ := valueobject.ParseID("550e8400-e29b-41d4-a716-446655440000")
	resourceTypeID, _ := valueobject.NewResourceTypeID(1)
	reservationDate, _ := valueobject.NewReservationDate(time.Now().Add(48 * time.Hour))
	reservationTime, _ := valueobject.NewReservationTime("10:00")

	res, _ := entity.ReconstructReservation(
		"550e8400-e29b-41d4-a716-446655440003",
		userID,
		resourceTypeID,
		reservationDate,
		reservationTime,
		"completed",
		"Test notes",
		0,
		time.Now(),
		time.Now(),
	)
	return res
}

// PastDeadlineReservation returns a reservation past cancellation deadline
// Reservation is 23 hours from now at 01:00, so deadline was 1 hour ago (yesterday at 01:00)
func PastDeadlineReservation() *entity.Reservation {
	userID, _ := valueobject.ParseID("550e8400-e29b-41d4-a716-446655440000")
	resourceTypeID, _ := valueobject.NewResourceTypeID(1)
	// Reservation is 23 hours from now
	reservationDate, _ := valueobject.NewReservationDate(time.Now().Add(23 * time.Hour))
	reservationTime, _ := valueobject.NewReservationTime("01:00")

	res, _ := entity.ReconstructReservation(
		"550e8400-e29b-41d4-a716-446655440004",
		userID,
		resourceTypeID,
		reservationDate,
		reservationTime,
		"pending",
		"Test notes",
		0,
		time.Now(),
		time.Now(),
	)
	return res
}

// ReservationDate returns a future reservation date
func ReservationDate() valueobject.ReservationDate {
	date, _ := valueobject.NewReservationDate(time.Now().Add(48 * time.Hour))
	return date
}

// ReservationTime returns a valid reservation time
func ReservationTime() valueobject.ReservationTime {
	t, _ := valueobject.NewReservationTime("10:00")
	return t
}

// BeforeBusinessHoursTime returns a time before business hours
func BeforeBusinessHoursTime() valueobject.ReservationTime {
	t, _ := valueobject.NewReservationTime("08:00")
	return t
}

// AfterBusinessHoursTime returns a time after business hours
func AfterBusinessHoursTime() valueobject.ReservationTime {
	t, _ := valueobject.NewReservationTime("18:00")
	return t
}

// ResourceTypeID returns a valid resource type ID
func ResourceTypeID() valueobject.ResourceTypeID {
	id, _ := valueobject.NewResourceTypeID(1)
	return id
}

// UserID returns a valid user ID
func UserID() valueobject.ID {
	id, _ := valueobject.ParseID("550e8400-e29b-41d4-a716-446655440000")
	return id
}
