package mapper

import (
	"bookings-api/internal/domain"
	"bookings-api/internal/http/response"

	"github.com/google/uuid"
)

func CreateBookingRequestToDomain(slotId uuid.UUID) domain.Booking {
	return domain.Booking{
		SlotID: slotId,
	}
}

func BookingToResponse(booking domain.Booking) response.Booking {
	return response.Booking{
		ID:             booking.ID,
		SlotID:         booking.SlotID,
		UserID:         booking.UserID,
		Status:         response.Status(booking.Status),
		ConferenceLink: booking.ConferenceLink,
		CreatedAt:      booking.CreatedAt,
	}
}
