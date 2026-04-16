package mapper

import (
	"bookings-api/internal/domain"
	"bookings-api/internal/repository/postgres/model"
)

func UserToModel(user domain.User) model.User {
	return model.User{
		ID:           user.ID,
		Email:        user.Email,
		PasswordHash: user.PasswordHash,
		Role:         model.Role(user.Role),
		CreatedAt:    user.CreatedAt,
	}
}

func UserToDomain(user model.User) domain.User {
	return domain.User{
		ID:           user.ID,
		Email:        user.Email,
		PasswordHash: user.PasswordHash,
		Role:         domain.Role(user.Role),
		CreatedAt:    user.CreatedAt,
	}
}
