package postgres

import (
	"context"
	"database/sql"
	"errors"

	"github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/application"
	"github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/domain"
	"github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/infrastructure/constants"
)

type UserRepository struct {
	connections databaseProvider
}

func NewUserRepository(connections databaseProvider) *UserRepository {
	return &UserRepository{connections: connections}
}

func (r *UserRepository) Create(ctx context.Context, user domain.User) error {
	db, err := r.connections.Database(ctx, constants.DBRopasOnline)
	if err != nil {
		return err
	}
	_, err = db.ExecContext(ctx, `INSERT INTO users (uuid, name, email) VALUES ($1, $2, $3)`, user.Uuid, user.Name, user.Email)
	if err != nil {
		return databaseError(ctx, "guardar usuario", err)
	}
	return nil
}

func (r *UserRepository) GetByUuid(ctx context.Context, userUuid string) (domain.User, error) {
	db, err := r.connections.Database(ctx, constants.DBRopasOnline)
	if err != nil {
		return domain.User{}, err
	}
	var user domain.User
	err = db.QueryRowContext(ctx, `SELECT uuid, name, email FROM users WHERE uuid = $1`, userUuid).Scan(&user.Uuid, &user.Name, &user.Email)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.User{}, application.ErrUserNotFound
	}
	if err != nil {
		return domain.User{}, databaseError(ctx, "consultar usuario", err)
	}
	return user, nil
}
