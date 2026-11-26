package application

import (
	"context"

	"github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/domain/user"
)

type UserRepository interface {
	FindByEmail(ctx context.Context, email string) (*user.User, error)
	Create(ctx context.Context, user *user.User) (int64, error)
	DeleteByID(ctx context.Context, id int64) error
}

type IdentityProvider interface {
	EmailExists(ctx context.Context, email string) (bool, error)
	SignUp(ctx context.Context, email, password string, mysqlUserID int64) (confirmed bool, err error)
	DeleteUser(ctx context.Context, username string) error
	ConfirmSignUp(ctx context.Context, username, code string) error
	ResendConfirmationCode(ctx context.Context, username string) (CodeDelivery, error)
	Login(ctx context.Context, username, password string) (Tokens, error)
}
