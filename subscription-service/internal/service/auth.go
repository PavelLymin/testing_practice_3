package service

import (
	"context"
	"errors"
	"net/mail"
	"strings"

	"subscription-service/internal/domain"
	"subscription-service/internal/repository"
	"subscription-service/internal/security"
)

type AuthService struct {
	users        repository.UserRepository
	hashPassword func(string) (string, error)
}

func NewAuthService(users repository.UserRepository) *AuthService {
	return &AuthService{users: users, hashPassword: security.HashPassword}
}

func (s *AuthService) Register(ctx context.Context, email, password string) (domain.User, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if len(email) == 0 || len(email) > 254 {
		return domain.User{}, domain.Invalid("email is required and must be at most 254 characters")
	}
	parsed, err := mail.ParseAddress(email)
	if err != nil || parsed.Address != email {
		return domain.User{}, domain.Invalid("invalid email address")
	}
	if len(password) < 8 || len(password) > 72 {
		return domain.User{}, domain.Invalid("password must contain between 8 and 72 bytes")
	}
	hash, err := s.hashPassword(password)
	if err != nil {
		return domain.User{}, err
	}
	return s.users.Create(ctx, email, hash)
}

func (s *AuthService) Login(ctx context.Context, email, password string) (domain.User, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	user, err := s.users.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return domain.User{}, domain.ErrUnauthorized
		}
		return domain.User{}, err
	}
	if !security.CheckPassword(user.PasswordHash, password) {
		return domain.User{}, domain.ErrUnauthorized
	}
	return user, nil
}

func (s *AuthService) GetUser(ctx context.Context, id int64) (domain.User, error) {
	return s.users.GetByID(ctx, id)
}
