package request

type CreateBookingRequest struct {
	SlotID               string `json:"slotId" binding:"required"`
	CreateConferenceLink bool   `json:"createConferenceLink"`
}
