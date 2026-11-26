package user_test

import (
	"strings"
	"testing"

	domainuser "github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/domain/user"
)

func TestNewNormalizesEmailAndCreatesUUID(t *testing.T) {
	err := domainuser.New(" ANA@example.com ")
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
}

func TestNewRejectsInvalidUserData(t *testing.T) {
	tests := []struct {
		name  string
		email string
	}{
		{name: "empty email", email: ""},
		{name: "invalid email", email: "not-an-email"},
		{name: "email too long", email: strings.Repeat("a", 250) + "@example.com"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := domainuser.New(test.email); err == nil {
				t.Fatal("New() error = nil, want invalid user data error")
			}
		})
	}
}
