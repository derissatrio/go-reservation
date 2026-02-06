package errors

type ErrorCode string

const (
	ReservationNotFound        ErrorCode = "RESV0404"
	ReservationTimePast        ErrorCode = "RESV0400"
	ReservationSlotUnavailable ErrorCode = "RESV0409"
	ReservationDuplicate       ErrorCode = "RESV0409"
	ReservationInvalidStatus   ErrorCode = "RESV0400"

	ValidationFailed     ErrorCode = "RESV0400"
	MissingRequiredField ErrorCode = "RESV0400"
	InvalidDateFormat    ErrorCode = "RESV0400"
	InvalidTimeFormat    ErrorCode = "RESV0400"
	InvalidTimezone      ErrorCode = "RESV0400"

	CancellationDeadlinePassed ErrorCode = "RESV0403"
	ModificationDeadlinePassed ErrorCode = "RESV0403"
	OutsideBusinessHours       ErrorCode = "RESV0400"
	SlotAlignmentInvalid       ErrorCode = "RESV0400"

	Unauthorized ErrorCode = "RESV0401"
	Forbidden    ErrorCode = "RESV0403"
	InvalidToken ErrorCode = "RESV0401"
	TokenExpired ErrorCode = "RESV0401"

	ResourceTypeNotFound ErrorCode = "RESV0404"

	InternalError    ErrorCode = "RESV0500"
	DatabaseError    ErrorCode = "RESV0500"
	ConcurrencyError ErrorCode = "RESV0409"

	ReservationTimeInvalid      ErrorCode = "RESV0400"
	ReservationDateInvalid      ErrorCode = "RESV0400"
	ReservationDateInPast       ErrorCode = "RESV0400"
	StatusInvalid               ErrorCode = "RESV0400"
	StatusTransition            ErrorCode = "RESV0400"
	ReservationInvalid          ErrorCode = "RESV0400"
	ReservationAlreadyCancelled ErrorCode = "RESV0400"
	CannotCancelCompleted       ErrorCode = "RESV0400"
)
