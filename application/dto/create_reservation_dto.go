package dto

type CreateReservationRequest struct {
	ResourceTypeID  int    `json:"resource_type_id" validate:"required,min=1"`
	ReservationDate string `json:"reservation_date" validate:"required"`
	ReservationTime string `json:"reservation_time" validate:"required"`
	CustomerNotes   string `json:"customer_notes,omitempty" validate:"omitempty,max=500"`
}

type ReservationResponse struct {
	ID              string `json:"id"`
	UserID          string `json:"user_id"`
	ResourceTypeID  int    `json:"resource_type_id"`
	ReservationDate string `json:"reservation_date"`
	ReservationTime string `json:"reservation_time"`
	Status          string `json:"status"`
	CustomerNotes   string `json:"customer_notes,omitempty"`
	CreatedAt       string `json:"created_at"`
	UpdatedAt       string `json:"updated_at"`
}
