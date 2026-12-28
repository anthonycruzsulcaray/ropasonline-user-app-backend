package test

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/domain"
	"github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/infrastructure/config"
	"github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/infrastructure/constants"
	"github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/infrastructure/postgres"
)

type failingDatabase struct {
	name string
	err  error
}

func (database *failingDatabase) Database(_ context.Context, name string) (*sql.DB, error) {
	database.name = name
	return nil, database.err
}

func TestPostgresRepositoriesSelectDatabaseForEachOperation(t *testing.T) {
	ctx := context.Background()
	database := &failingDatabase{err: errors.New("conexión no disponible")}
	users := postgres.NewUserRepository(database)
	purchases := postgres.NewPurchaseRepository(database)
	operations := []struct {
		name string
		run  func() error
	}{
		{"crear usuario", func() error { return users.Create(ctx, domain.User{}) }},
		{"consultar usuario", func() error { _, err := users.GetByUuid(ctx, "usuario"); return err }},
		{"crear compra", func() error { return purchases.Create(ctx, domain.Purchase{}) }},
		{"consultar compra", func() error { _, err := purchases.GetByUuid(ctx, "usuario", "compra"); return err }},
		{"listar compras", func() error { _, err := purchases.List(ctx, "usuario", 1, 0); return err }},
		{"actualizar compra", func() error { _, err := purchases.Update(ctx, domain.Purchase{}); return err }},
		{"eliminar compra", func() error { return purchases.Delete(ctx, "usuario", "compra") }},
	}
	for _, operation := range operations {
		t.Run(operation.name, func(t *testing.T) {
			database.name = ""
			if err := operation.run(); !errors.Is(err, database.err) {
				t.Errorf("se esperaba el error de conexión: %v", err)
			}
			if database.name != constants.DBRopasOnline {
				t.Errorf("se recibió la base %q", database.name)
			}
		})
	}
}

func TestPostgresDatabaseNameIsRequired(t *testing.T) {
	connections := postgres.NewConnections(config.Config{})
	t.Cleanup(func() {
		if err := connections.Close(); err != nil {
			t.Errorf("no se pudieron cerrar los pools: %v", err)
		}
	})
	for _, name := range []string{"", " ", "\t"} {
		t.Run("nombre "+name, func(t *testing.T) {
			if _, err := connections.Database(context.Background(), name); err == nil {
				t.Error("se debía rechazar el nombre vacío")
			}
		})
	}
}

func TestPostgresDatabaseRespectsCancellation(t *testing.T) {
	connections := postgres.NewConnections(config.Config{})
	t.Cleanup(func() {
		if err := connections.Close(); err != nil {
			t.Errorf("no se pudieron cerrar los pools: %v", err)
		}
	})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := connections.Database(ctx, "principal"); !errors.Is(err, context.Canceled) {
		t.Errorf("se esperaba la cancelación: %v", err)
	}
}

func TestPostgresRejectsClosedConnections(t *testing.T) {
	connections := postgres.NewConnections(config.Config{})
	if err := connections.Close(); err != nil {
		t.Fatalf("no se pudieron cerrar los pools: %v", err)
	}
	if _, err := connections.Database(context.Background(), "principal"); err == nil {
		t.Error("un administrador cerrado no debe devolver conexiones")
	}
}
