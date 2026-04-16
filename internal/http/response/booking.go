package response

import (
	"time"

	"github.com/google/uuid"
)

type Status string

const (
	StatusActive    Status = "active"
	StatusCancelled Status = "cancelled"
)

type Booking struct {
	ID             uuid.UUID `json:"id"`
	SlotID         uuid.UUID `json:"slotId"`
	UserID         uuid.UUID `json:"userId"`
	Status         Status    `json:"status"`
	ConferenceLink *string   `json:"conferenceLink"`
	CreatedAt      time.Time `json:"createdAt"`
}

type BookingResponse struct {
	Booking Booking `json:"booking"`
}

type UserBookingsResponse struct {
	Bookings []Booking `json:"bookings"`
}

type BookingsListResponse struct {
	Bookings   []Booking  `json:"bookings"`
	Pagination Pagination `json:"pagination"`
}
