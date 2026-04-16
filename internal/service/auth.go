package service

import (
	"bookings-api/internal/auth"
	"bookings-api/internal/domain"
	"bookings-api/internal/pkg"
	"context"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type AuthRepository interface {
	EnsureUser(ctx context.Context, user domain.User) error
	CreateUser(ctx context.Context, user domain.User) (domain.User, error)
	GetUserByEmail(ctx context.Context, email string) (domain.User, error)
}

type AuthService struct {
	repo       AuthRepository
	jwtManager *auth.JWTManager
}

func NewAuthSerice(r AuthRepository, m *auth.JWTManager) *AuthService {
	return &AuthService{repo: r, jwtManager: m}
}

func (s *AuthService) DummyLogin(ctx context.Context, role domain.Role) (string, error) {
	var userID uuid.UUID
	var email string

	if role == domain.RoleAdmin {
		userID = auth.DummyAdminID
		email = "admin@example.com"
	} else {
		userID = auth.DummyUserID
		email = "user@example.com"
	}

	if err := s.repo.EnsureUser(ctx, domain.User{
		ID:    userID,
		Email: email,
		Role:  role,
	}); err != nil {
		return "", err
	}

	return s.jwtManager.GenerateToken(userID.String(), role)
}

func (s *AuthService) Register(ctx context.Context, email, password string, role domain.Role) (domain.User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return domain.User{}, err
	}

	user, err := s.repo.CreateUser(ctx, domain.User{
		ID:           uuid.New(),
		Email:        email,
		PasswordHash: string(hash),
		Role:         role,
	})
	if err != nil {
		return domain.User{}, err
	}

	user.PasswordHash = ""
	return user, nil
}

func (s *AuthService) Login(ctx context.Context, email, password string) (string, error) {
	user, err := s.repo.GetUserByEmail(ctx, email)
	if err != nil {
		if err == pkg.ErrorUserNotFound {
			return "", pkg.ErrorInvalidCredentials
		}
		return "", err
	}

	if user.PasswordHash == "" || bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
		return "", pkg.ErrorInvalidCredentials
	}

	return s.jwtManager.GenerateToken(user.ID.String(), user.Role)
}
