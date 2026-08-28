package domain

import "time"

type Property struct {
	ID          string    `json:"id"`
	OwnerID     string    `json:"owner_id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	AddressLine string    `json:"address_line"`
	City        string    `json:"city"`
	State       string    `json:"state"`
	Country     string    `json:"country"`
	PostalCode  string    `json:"postal_code"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

type Room struct {
	ID           string    `json:"id"`
	PropertyID   string    `json:"property_id"`
	PropertyName string    `json:"property_name,omitempty"`
	City         string    `json:"city,omitempty"`
	Name         string    `json:"name"`
	Description  string    `json:"description"`
	RoomType     string    `json:"room_type"`
	MaxGuests    int       `json:"max_guests"`
	TotalUnits   int       `json:"total_units"`
	BasePrice    float64   `json:"base_price"`
	Currency     string    `json:"currency"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
}

type CreatePropertyInput struct {
	Name        string `json:"name" binding:"required,max=255"`
	Description string `json:"description" binding:"omitempty,max=5000"`
	AddressLine string `json:"address_line" binding:"required,max=255"`
	City        string `json:"city" binding:"required,max=100"`
	State       string `json:"state" binding:"required,max=100"`
	Country     string `json:"country" binding:"required,max=100"`
	PostalCode  string `json:"postal_code" binding:"required,max=20"`
}

type CreateRoomInput struct {
	Name        string  `json:"name" binding:"required,max=255"`
	Description string  `json:"description" binding:"omitempty,max=5000"`
	RoomType    string  `json:"room_type" binding:"required,max=100"`
	MaxGuests   int     `json:"max_guests" binding:"required,min=1,max=100"`
	TotalUnits  int     `json:"total_units" binding:"required,min=1,max=1000"`
	BasePrice   float64 `json:"base_price" binding:"required,gt=0"`
	Currency    string  `json:"currency" binding:"required,len=3,uppercase"`
}

type SearchFilter struct {
	City     string
	Guests   int
	Page     int
	PageSize int
}
