package application_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/application"
	"github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/domain/user"
)

type fakeUserRepository struct {
	user      *user.User
	createErr error
	deleteErr error
	events    *[]string
	created   *user.User
	deletedID int64
}

func (r *fakeUserRepository) FindByEmail(_ context.Context, _ string) (*user.User, error) {
	*r.events = append(*r.events, "mysql.find")
	return r.user, nil
}

func (r *fakeUserRepository) Create(_ context.Context, newUser *user.User) (int64, error) {
	*r.events = append(*r.events, "mysql.create")
	r.created = newUser
	if r.createErr != nil {
		return 0, r.createErr
	}
	return 42, nil
}

func (r *fakeUserRepository) DeleteByID(_ context.Context, id int64) error {
	*r.events = append(*r.events, "mysql.delete")
	r.deletedID = id
	return r.deleteErr
}

type fakeIdentityProvider struct {
	exists      bool
	signUpErr   error
	deleteErr   error
	confirmed   bool
	events      *[]string
	username    string
	email       string
	password    string
	mysqlUserID int64
	deletedUser string
}

func (p *fakeIdentityProvider) EmailExists(_ context.Context, _ string) (bool, error) {
	*p.events = append(*p.events, "cognito.find")
	return p.exists, nil
}

func (p *fakeIdentityProvider) SignUp(_ context.Context, email, password string, mysqlUserID int64) (bool, error) {
	*p.events = append(*p.events, "cognito.create")
	p.username, p.email, p.password = email, email, password
	p.mysqlUserID = mysqlUserID
	return p.confirmed, p.signUpErr
}

func (p *fakeIdentityProvider) DeleteUser(_ context.Context, username string) error {
	*p.events = append(*p.events, "cognito.delete")
	p.deletedUser = username
	return p.deleteErr
}

func (p *fakeIdentityProvider) ConfirmSignUp(context.Context, string, string) error {
	return nil
}

func (p *fakeIdentityProvider) ResendConfirmationCode(context.Context, string) (application.CodeDelivery, error) {
	return application.CodeDelivery{}, nil
}

func (p *fakeIdentityProvider) Login(context.Context, string, string) (application.Tokens, error) {
	return application.Tokens{}, nil
}

func TestRegisterChecksBothStoresThenCreatesUser(t *testing.T) {
	events := []string{}
	users := &fakeUserRepository{events: &events}
	identity := &fakeIdentityProvider{events: &events, confirmed: true}
	service := application.NewAuthService(users, identity)

	confirmed, err := service.Register(context.Background(), " ANA@example.com ", "password")
	if err != nil {
		t.Fatalf("register user: %v", err)
	}
	if !confirmed {
		t.Fatal("confirmed = false, want true")
	}

	wantEvents := []string{"mysql.find", "cognito.find", "mysql.create", "cognito.create"}
	if !reflect.DeepEqual(events, wantEvents) {
		t.Fatalf("events = %v, want %v", events, wantEvents)
	}
	if users.created == nil {
		t.Fatal("MySQL user was not created")
	}
	if users.created.Id != 42 || identity.mysqlUserID != 42 {
		t.Fatalf("MySQL user ID = %d, Cognito _id = %d, want both 42", users.created.Id, identity.mysqlUserID)
	}
	if identity.username != "ana@example.com" {
		t.Fatalf("Cognito username = %q, want email", identity.username)
	}
	if identity.email != "ana@example.com" || identity.password != "password" {
		t.Fatalf("unexpected Cognito signup values: email %q", identity.email)
	}
}

func TestRegisterStopsWhenEmailExistsInCognito(t *testing.T) {
	events := []string{}
	users := &fakeUserRepository{events: &events}
	identity := &fakeIdentityProvider{events: &events, exists: true}
	service := application.NewAuthService(users, identity)

	_, err := service.Register(context.Background(), "ana@example.com", "password")
	if !errors.Is(err, application.ErrEmailAlreadyExistsInCognito) {
		t.Fatalf("error = %v, want Cognito duplicate error", err)
	}
	wantEvents := []string{"mysql.find", "cognito.find"}
	if !reflect.DeepEqual(events, wantEvents) {
		t.Fatalf("events = %v, want %v", events, wantEvents)
	}
	if users.created != nil {
		t.Fatal("MySQL user was created despite Cognito duplicate")
	}
}

func TestRegisterStopsWhenEmailExistsInMySQL(t *testing.T) {
	events := []string{}
	if err := user.New("ana@example.com"); err != nil {
		t.Fatalf("create existing user: %v", err)
	}
	users := &fakeUserRepository{events: &events, user: &user.User{Id: 7, Uuid: "existing", Email: "ana@example.com"}}
	identity := &fakeIdentityProvider{events: &events}
	service := application.NewAuthService(users, identity)

	_, err := service.Register(context.Background(), "ana@example.com", "password")
	if !errors.Is(err, application.ErrEmailAlreadyExists) {
		t.Fatalf("error = %v, want MySQL duplicate error", err)
	}
	wantEvents := []string{"mysql.find"}
	if !reflect.DeepEqual(events, wantEvents) {
		t.Fatalf("events = %v, want %v", events, wantEvents)
	}
}

func TestRegisterRemovesMySQLUserIfCognitoSignupFails(t *testing.T) {
	events := []string{}
	users := &fakeUserRepository{events: &events}
	identity := &fakeIdentityProvider{events: &events, signUpErr: errors.New("cognito unavailable")}
	service := application.NewAuthService(users, identity)

	_, err := service.Register(context.Background(), "ana@example.com", "password")
	if err == nil {
		t.Fatal("register error = nil, want Cognito signup error")
	}
	if users.deletedID != 42 {
		t.Fatalf("deleted MySQL user ID = %d, want 42", users.deletedID)
	}
	wantEvents := []string{"mysql.find", "cognito.find", "mysql.create", "cognito.create", "mysql.delete"}
	if !reflect.DeepEqual(events, wantEvents) {
		t.Fatalf("events = %v, want %v", events, wantEvents)
	}
}

func TestRegisterReportsFailedMySQLCompensation(t *testing.T) {
	events := []string{}
	users := &fakeUserRepository{events: &events, deleteErr: errors.New("database unavailable")}
	identity := &fakeIdentityProvider{events: &events, signUpErr: errors.New("cognito unavailable")}
	service := application.NewAuthService(users, identity)

	_, err := service.Register(context.Background(), "ana@example.com", "password")
	if !errors.Is(err, application.ErrRegistrationInconsistent) {
		t.Fatalf("error = %v, want inconsistent registration error", err)
	}
}
