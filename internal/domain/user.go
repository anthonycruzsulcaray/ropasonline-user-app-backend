package domain

import (
	"errors"
	"net/mail"
	"strings"
)

var ErrInvalidUser = errors.New("invalid user")

type User struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

func NewUser(id, name, email string) (User, error) {
	id = strings.TrimSpace(id)
	name = strings.TrimSpace(name)
	email = strings.TrimSpace(email)

	if !validText(id, 128) || !validText(name, 200) || !validText(email, 254) {
		return User{}, ErrInvalidUser
	}

	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email {
		return User{}, ErrInvalidUser
	}

	return User{ID: id, Name: name, Email: email}, nil
}
