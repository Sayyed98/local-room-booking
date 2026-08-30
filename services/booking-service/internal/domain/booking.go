package domain

import "time"

type Booking struct {
	ID               string    `json:"id"`
	Reference        string    `json:"reference"`
	CustomerID       string    `json:"customer_id"`
	RoomID           string    `json:"room_id"`
	PropertyID       string    `json:"property_id"`
	CheckInDate      time.Time `json:"check_in_date"`
	CheckOutDate     time.Time `json:"check_out_date"`
	GuestsCount      int       `json:"guests_count"`
	PricePerNight    float64   `json:"price_per_night"`
	TotalAmount      float64   `json:"total_amount"`
	Currency         string    `json:"currency"`
	Status           string    `json:"status"`
	CancellationReason string  `json:"cancellation_reason,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
}

type CreateInput struct {
	RoomID       string `json:"room_id" binding:"required,uuid"`
	CheckInDate  string `json:"check_in_date" binding:"required"`
	CheckOutDate string `json:"check_out_date" binding:"required"`
	GuestsCount  int    `json:"guests_count" binding:"required,min=1,max=100"`
}
