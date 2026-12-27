package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/domain"
	"github.com/google/uuid"
)

var ErrUserNotFound = errors.New("user not found")

type UserRepository interface {
	Create(ctx context.Context, user domain.User) error
	GetByUuid(ctx context.Context, userUuid string) (domain.User, error)
}

type UserService struct {
	users UserRepository
}

func NewUserService(users UserRepository) *UserService {
	return &UserService{users: users}
}

func (s *UserService) Create(ctx context.Context, name, email string) (domain.User, error) {
	id := newID()
	user, err := domain.NewUser(id, name, email)
	if err != nil {
		return domain.User{}, err
	}
	if err := s.users.Create(ctx, user); err != nil {
		return domain.User{}, fmt.Errorf("save user: %w", err)
	}

	return user, nil
}

func (s *UserService) GetByUuid(ctx context.Context, userUuid string) (domain.User, error) {
	user, err := s.users.GetByUuid(ctx, userUuid)
	if err != nil {
		return domain.User{}, fmt.Errorf("get user: %w", err)
	}
	return user, nil
}

func newID() string {
	return uuid.NewString()
}
