package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/infrastructure/config"
	_ "github.com/jackc/pgx/v5/stdlib"
)

type Connections struct {
	lock      chan struct{}
	config    config.Config
	databases map[string]*sql.DB
	isClosed  bool
}

type databaseProvider interface {
	Database(context.Context, string) (*sql.DB, error)
}

func NewConnections(cfg config.Config) *Connections {
	connections := &Connections{
		lock:      make(chan struct{}, 1),
		config:    cfg,
		databases: make(map[string]*sql.DB),
	}
	connections.lock <- struct{}{}
	return connections
}

func (connections *Connections) Database(ctx context.Context, name string) (*sql.DB, error) {
	if connections == nil {
		return nil, errors.New("el administrador de conexiones PostgreSQL es obligatorio")
	}
	if strings.TrimSpace(name) == "" {
		return nil, errors.New("el nombre de la base de datos es obligatorio")
	}
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-connections.lock:
	}
	defer func() { connections.lock <- struct{}{} }()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if connections.isClosed {
		return nil, errors.New("el administrador de conexiones PostgreSQL está cerrado")
	}
	if db, ok := connections.databases[name]; ok {
		return db, nil
	}
	cfg := connections.config
	connection := url.URL{
		Scheme:  "postgres",
		User:    url.UserPassword(cfg.DBUser, cfg.DBPassword),
		Host:    net.JoinHostPort(cfg.DBHost, cfg.DBPort),
		Path:    "/" + name,
		RawPath: "/" + url.PathEscape(name),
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
	connections.databases[name] = db
	return db, nil
}

func (connections *Connections) Close() error {
	<-connections.lock
	defer func() { connections.lock <- struct{}{} }()
	if connections.isClosed {
		return nil
	}
	connections.isClosed = true
	var closeErr error
	for _, db := range connections.databases {
		if err := db.Close(); err != nil {
			closeErr = errors.Join(closeErr, errors.New("no se pudo cerrar un pool PostgreSQL"))
		}
	}
	return closeErr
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
