package test

import (
	"errors"
	"strings"
	"testing"

	"github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/domain"
)

func TestNewUser(t *testing.T) {
	user, err := domain.NewUser(" 11111111-1111-4111-8111-111111111111 ", " Ana ", "ana@example.com")
	if err != nil {
		t.Fatalf("NewUser() error = %v", err)
	}
	if user.Uuid != "11111111-1111-4111-8111-111111111111" || user.Name != "Ana" {
		t.Fatalf("NewUser() = %+v, want trimmed ID and name", user)
	}
}

func TestNewUserRejectsInvalidValues(t *testing.T) {
	tests := []struct {
		name  string
		id    string
		label string
		email string
	}{
		{name: "missing ID", label: "Ana", email: "ana@example.com"},
		{name: "missing name", id: "11111111-1111-4111-8111-111111111111", email: "ana@example.com"},
		{name: "invalid email", id: "11111111-1111-4111-8111-111111111111", label: "Ana", email: "not-an-email"},
		{name: "nombre demasiado largo", id: "11111111-1111-4111-8111-111111111111", label: strings.Repeat("a", 201), email: "ana@example.com"},
		{name: "nombre con carácter nulo", id: "11111111-1111-4111-8111-111111111111", label: "Ana\x00", email: "ana@example.com"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := domain.NewUser(test.id, test.label, test.email)
			if !errors.Is(err, domain.ErrInvalidUser) {
				t.Fatalf("NewUser() error = %v, want %v", err, domain.ErrInvalidUser)
			}
		})
	}
}
