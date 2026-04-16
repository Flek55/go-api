package mapper

import (
	"bookings-api/internal/domain"
	"bookings-api/internal/http/response"
)

func UserToResponse(user domain.User) response.User {
	return response.User{
		ID:        user.ID,
		Email:     user.Email,
		Role:      string(user.Role),
		CreatedAt: user.CreatedAt,
	}
}
