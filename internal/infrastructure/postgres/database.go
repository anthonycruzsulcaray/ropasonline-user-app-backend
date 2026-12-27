package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"time"

	"github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/infrastructure/config"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func Open(ctx context.Context, cfg config.Config) (*sql.DB, error) {
	connection := url.URL{
		Scheme:  "postgres",
		User:    url.UserPassword(cfg.DBUser, cfg.DBPassword),
		Host:    net.JoinHostPort(cfg.DBHost, cfg.DBPort),
		Path:    "/" + cfg.DBName,
		RawPath: "/" + url.PathEscape(cfg.DBName),
	}
	query := connection.Query()
	query.Set("sslmode", cfg.DBSSLMode)
	connection.RawQuery = query.Encode()

	db, err := sql.Open("pgx", connection.String())
	if err != nil {
		return nil, errors.New("configurar conexión PostgreSQL")
	}
	db.SetMaxOpenConns(cfg.DBMaxOpenConns)
	db.SetMaxIdleConns(cfg.DBMaxOpenConns)
	db.SetConnMaxLifetime(30 * time.Minute)
	if err := db.PingContext(ctx); err != nil {
		if closeErr := db.Close(); closeErr != nil {
			return nil, errors.New("no se pudo conectar ni cerrar el pool PostgreSQL")
		}
		return nil, databaseError(ctx, "conectar con PostgreSQL", err)
	}
	return db, nil
}

func databaseError(ctx context.Context, operation string, err error) error {
	if ctx.Err() != nil {
		return fmt.Errorf("%s: %w", operation, ctx.Err())
	}
	type sqlStateError interface {
		SQLState() string
	}
	var stateErr sqlStateError
	if errors.As(err, &stateErr) {
		state := stateErr.SQLState()
		if len(state) == 5 {
			if _, parseErr := strconv.ParseUint(state, 36, 32); parseErr == nil {
				return fmt.Errorf("%s: error PostgreSQL SQLSTATE %s", operation, state)
			}
		}
	}
	return fmt.Errorf("%s: error de PostgreSQL", operation)
}
