package mysql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/domain/user"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*user.User, error) {
	query := "SELECT id, uuid, email FROM users WHERE email = ?"
	row := r.db.QueryRowContext(ctx, query, email)

	user := user.User{}
	err := row.Scan(&user.Id, &user.Uuid, &user.Email)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("scan user by email: %w", err)
	}
	return &user, nil
}

func (r *UserRepository) Create(ctx context.Context, user *user.User) (int64, error) {
	result, err := r.db.ExecContext(ctx,
		`INSERT INTO users (uuid, email, created_at, updated_at) VALUES (?, ?, ?, NULL)`,
		user.Uuid, user.Email, time.Now().UTC())
	if err != nil {
		return 0, fmt.Errorf("insert user: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("get inserted user ID: %w", err)
	}
	return id, nil
}

func (r *UserRepository) DeleteByID(ctx context.Context, id int64) error {
	result, err := r.db.ExecContext(ctx, `DELETE FROM users WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete user by ID: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get deleted user count: %w", err)
	}
	if rowsAffected != 1 {
		return fmt.Errorf("delete user by ID: affected %d rows, want 1", rowsAffected)
	}
	return nil
}
