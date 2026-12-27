package domain

import (
	"errors"
	"net/mail"
	"strings"

	"github.com/google/uuid"
)

var ErrInvalidUser = errors.New("invalid user")

type User struct {
	Uuid  string `json:"uuid"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

func NewUser(userUuid, name, email string) (User, error) {
	userUuid = strings.TrimSpace(userUuid)
	name = strings.TrimSpace(name)
	email = strings.TrimSpace(email)

	parsedUuid, err := uuid.Parse(userUuid)
	if err != nil || parsedUuid.String() != userUuid {
		return User{}, ErrInvalidUser
	}
	if !validText(name, 200) || !validText(email, 254) {
		return User{}, ErrInvalidUser
	}

	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email {
		return User{}, ErrInvalidUser
	}

	return User{Uuid: userUuid, Name: name, Email: email}, nil
}
