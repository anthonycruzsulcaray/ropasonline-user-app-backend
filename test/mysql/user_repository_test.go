package mysql_test

import (
	"context"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"

	domainuser "github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/domain/user"
	mysqladapter "github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/infrastructure/persistence/mysql"
)

func TestCreateInsertsUserWithoutNameOrPasswordFields(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create SQL mock: %v", err)
	}
	defer db.Close()

	newUser := &domainuser.User{Uuid: "4f35d571-9c13-41c5-8060-cb65ec2cb64a", Email: "ana@example.com"}

	mock.ExpectExec(`INSERT INTO users \(uuid, email, created_at, updated_at\) VALUES \(\?, \?, \?, NULL\)`).
		WithArgs(newUser.Uuid, newUser.Email, sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(42, 1))

	repository := mysqladapter.NewUserRepository(db)
	id, err := repository.Create(context.Background(), newUser)
	if err != nil {
		t.Fatalf("save user: %v", err)
	}
	if id != 42 {
		t.Errorf("inserted ID = %d, want 42", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet SQL expectations: %v", err)
	}
}

func TestCreateReturnsInsertError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create SQL mock: %v", err)
	}
	defer db.Close()

	newUser := &domainuser.User{Uuid: "4f35d571-9c13-41c5-8060-cb65ec2cb64a", Email: "ana@example.com"}

	mock.ExpectExec(`INSERT INTO users \(uuid, email, created_at, updated_at\) VALUES \(\?, \?, \?, NULL\)`).
		WithArgs(newUser.Uuid, newUser.Email, sqlmock.AnyArg()).
		WillReturnError(context.DeadlineExceeded)

	repository := mysqladapter.NewUserRepository(db)
	_, err = repository.Create(context.Background(), newUser)
	if err == nil {
		t.Fatal("Create() error = nil, want insert error")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet SQL expectations: %v", err)
	}
}

func TestDeleteByIDDeletesOneUser(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create SQL mock: %v", err)
	}
	defer db.Close()

	mock.ExpectExec(`DELETE FROM users WHERE id = \?`).
		WithArgs(int64(42)).
		WillReturnResult(sqlmock.NewResult(0, 1))

	repository := mysqladapter.NewUserRepository(db)
	if err := repository.DeleteByID(context.Background(), 42); err != nil {
		t.Fatalf("delete user: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet SQL expectations: %v", err)
	}
}

func TestFindByEmailReconstitutesDatabaseIDAndUUID(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create SQL mock: %v", err)
	}
	defer db.Close()

	const uuid = "4f35d571-9c13-41c5-8060-cb65ec2cb64a"
	mock.ExpectQuery(`(?s)SELECT id, uuid.*WHERE email = \?`).
		WithArgs("ana@example.com").
		WillReturnRows(sqlmock.NewRows([]string{"id", "uuid", "email"}).
			AddRow(uint64(42), uuid, "ana@example.com"))

	repository := mysqladapter.NewUserRepository(db)
	found, err := repository.FindByEmail(context.Background(), "ana@example.com")
	if err != nil {
		t.Fatalf("find user: %v", err)
	}
	if found == nil {
		t.Fatal("FindByEmail() = nil, want user")
	}
	if found.Id != 42 || found.Uuid != uuid {
		t.Errorf("user IDs = (%d, %q), want (42, %q)", found.Id, found.Uuid, uuid)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet SQL expectations: %v", err)
	}
}
