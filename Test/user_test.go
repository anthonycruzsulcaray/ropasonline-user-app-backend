package test

import (
	"errors"
	"strings"
	"testing"

	"github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/domain"
)

func TestNewUser(t *testing.T) {
	user, err := domain.NewUser(" user-1 ", " Ana ", "ana@example.com")
	if err != nil {
		t.Fatalf("NewUser() error = %v", err)
	}
	if user.ID != "user-1" || user.Name != "Ana" {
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
		{name: "missing name", id: "user-1", email: "ana@example.com"},
		{name: "invalid email", id: "user-1", label: "Ana", email: "not-an-email"},
		{name: "nombre demasiado largo", id: "user-1", label: strings.Repeat("a", 201), email: "ana@example.com"},
		{name: "nombre con carácter nulo", id: "user-1", label: "Ana\x00", email: "ana@example.com"},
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
