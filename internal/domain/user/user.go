package user

import (
	"fmt"
	"net/mail"
	"strings"
)

type User struct {
	Id    uint64
	Uuid  string
	Email string
}

func New(email string) error {
	err := validateEmail(email)
	if err != nil {
		return err
	}
	return nil
}

func validateEmail(email string) error {
	email = strings.ToLower(strings.TrimSpace(email))

	if len(email) > 50 {
		return fmt.Errorf("email must contain at most 50 characters")
	}
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email {
		return fmt.Errorf("email is invalid")
	}
	return nil
}
