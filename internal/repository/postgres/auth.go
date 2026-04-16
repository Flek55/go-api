package postgres

import (
	"bookings-api/internal/domain"
	"bookings-api/internal/pkg"
	"bookings-api/internal/repository/postgres/mapper"
	"bookings-api/internal/repository/postgres/model"
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type AuthRepository struct {
	db *gorm.DB
}

func NewAuthRepository(db *gorm.DB) *AuthRepository {
	return &AuthRepository{db: db}
}

func (r *AuthRepository) EnsureUser(ctx context.Context, user domain.User) error {
	userModel := mapper.UserToModel(user)

	return r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "id"}},
			DoUpdates: clause.Assignments(map[string]any{
				"email": userModel.Email,
				"role":  userModel.Role,
			}),
		}).
		Create(&userModel).Error
}

func (r *AuthRepository) CreateUser(ctx context.Context, user domain.User) (domain.User, error) {
	userModel := mapper.UserToModel(user)

	if err := r.db.WithContext(ctx).Create(&userModel).Error; err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return domain.User{}, pkg.ErrorUserAlreadyExists
		}
		return domain.User{}, err
	}

	return mapper.UserToDomain(userModel), nil
}

func (r *AuthRepository) GetUserByEmail(ctx context.Context, email string) (domain.User, error) {
	var userModel model.User
	if err := r.db.WithContext(ctx).Where("email = ?", email).First(&userModel).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.User{}, pkg.ErrorUserNotFound
		}
		return domain.User{}, err
	}

	return mapper.UserToDomain(userModel), nil
}
