package application

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/domain/user"
	"github.com/google/uuid"
)

var (
	ErrEmailAlreadyExists          = errors.New("email already exists in MySQL")
	ErrEmailAlreadyExistsInCognito = errors.New("email already exists in Cognito")
	ErrInvalidCredentials          = errors.New("invalid credentials")
	ErrUserNotConfirmed            = errors.New("user is not confirmed")
	ErrInvalidConfirmationCode     = errors.New("invalid confirmation code")
	ErrExpiredConfirmationCode     = errors.New("confirmation code expired")
	ErrWeakPassword                = errors.New("password does not meet requirements")
	ErrInvalidInput                = errors.New("invalid input")
	ErrRateLimited                 = errors.New("too many requests")
	ErrUserNotFound                = errors.New("user not found")
	ErrUserAlreadyConfirmed        = errors.New("user is already confirmed")
	ErrCodeDeliveryFailure         = errors.New("confirmation code delivery failed")
	ErrRegistrationInconsistent    = errors.New("registration compensation failed")
)

type CodeDelivery struct {
	DeliveryMedium string
	Destination    string
}

type Tokens struct {
	AccessToken  string
	IDToken      string
	RefreshToken string
	TokenType    string
	ExpiresIn    int32
}

type AuthService struct {
	users   UserRepository
	cognito IdentityProvider
}

func NewAuthService(users UserRepository, cognito IdentityProvider) *AuthService {
	return &AuthService{users: users, cognito: cognito}
}

func (service *AuthService) Register(ctx context.Context, email, password string) (bool, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	var username_uuid_v4 = uuid.New()
	username_uuid := username_uuid_v4.String()

	errValidate := user.New(email)
	if errValidate != nil {
		return false, fmt.Errorf("validation: %w", errValidate)
	}

	existingUser, err := service.users.FindByEmail(ctx, email)
	if err != nil {
		return false, fmt.Errorf("check user email in MySQL: %w", err)
	}
	if existingUser != nil {
		return false, ErrEmailAlreadyExists
	}

	existsInCognito, err := service.cognito.EmailExists(ctx, email)
	if err != nil {
		return false, fmt.Errorf("check user email in Cognito: %w", err)
	}
	if existsInCognito {
		return false, ErrEmailAlreadyExistsInCognito
	}

	newUser := &user.User{
		Uuid:  username_uuid,
		Email: email,
	}
	mysqlUserID, err := service.users.Create(ctx, newUser)
	if err != nil {
		return false, fmt.Errorf("save user in MySQL: %w", err)
	}
	// newUser.Id = uint64(mysqlUserID)

	confirmed, err := service.cognito.SignUp(ctx, email, password, mysqlUserID)
	if err != nil {
		if deleteErr := service.users.DeleteByID(ctx, mysqlUserID); deleteErr != nil {
			return false, fmt.Errorf("%w: sign up with Cognito: %v; remove MySQL user: %w",
				ErrRegistrationInconsistent, err, deleteErr)
		}
		return false, err
	}
	return confirmed, nil
}

func (service *AuthService) Confirm(ctx context.Context, email, code string) error {
	existingUser, err := service.users.FindByEmail(ctx, email)
	if err != nil {
		return fmt.Errorf("find user in MySQL: %w", err)
	}
	if existingUser == nil {
		return ErrUserNotFound
	}
	return service.cognito.ConfirmSignUp(ctx, existingUser.Email, code)
}

func (service *AuthService) ResendConfirmation(ctx context.Context, email string) (CodeDelivery, error) {
	existingUser, err := service.users.FindByEmail(ctx, email)
	if err != nil {
		return CodeDelivery{}, fmt.Errorf("find user in MySQL: %w", err)
	}
	if existingUser == nil {
		return CodeDelivery{}, ErrUserNotFound
	}
	return service.cognito.ResendConfirmationCode(ctx, existingUser.Email)
}

func (service *AuthService) Login(ctx context.Context, email, password string) (Tokens, error) {
	existingUser, err := service.users.FindByEmail(ctx, email)
	if err != nil {
		return Tokens{}, fmt.Errorf("find user in MySQL: %w", err)
	}
	if existingUser == nil {
		return Tokens{}, ErrInvalidCredentials
	}
	return service.cognito.Login(ctx, existingUser.Email, password)
}
