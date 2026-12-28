package test

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/application"
	"github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/domain"
	"github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/infrastructure/config"
	"github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/infrastructure/constants"
	"github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/infrastructure/postgres"
	httptransport "github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/transport/http"
	"github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/transport/http/dto"
)

func loadPostgresTestConfig(t *testing.T) (config.Config, string) {
	t.Helper()
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("configuración de PostgreSQL de pruebas inválida: %v", err)
	}
	databaseName := strings.TrimSpace(os.Getenv("TEST_DB_NAME"))
	if databaseName == "" {
		t.Fatal("TEST_DB_NAME debe indicar una base de datos de pruebas")
	}
	return cfg, databaseName
}

type testDatabase struct {
	db *sql.DB
}

func (database testDatabase) Database(ctx context.Context, name string) (*sql.DB, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if name != constants.DBRopasOnline {
		return nil, errors.New("base de datos inesperada en la prueba")
	}
	return database.db, nil
}

func TestPostgresOpenSelectsDatabase(t *testing.T) {
	t.Setenv("DB_NAME", "nombre_que_no_debe_utilizarse")
	cfg, databaseName := loadPostgresTestConfig(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	connections := postgres.NewConnections(cfg)
	db, err := connections.Database(ctx, databaseName)
	if err != nil {
		t.Fatalf("no se pudo conectar a la base solicitada: %v", err)
	}
	t.Cleanup(func() {
		if err := connections.Close(); err != nil {
			t.Errorf("no se pudo cerrar el pool de pruebas: %v", err)
		}
	})
	reused, err := connections.Database(ctx, databaseName)
	if err != nil || reused != db {
		t.Fatalf("no se reutilizó el pool de la base solicitada: %v", err)
	}
	var actualName string
	if err := db.QueryRowContext(ctx, "SELECT current_database()").Scan(&actualName); err != nil {
		t.Fatalf("no se pudo consultar la base seleccionada: %v", err)
	}
	if actualName != databaseName {
		t.Errorf("se seleccionó la base %q en lugar de %q", actualName, databaseName)
	}
}

func TestPostgresPurchasePersistence(t *testing.T) {
	t.Chdir("..")
	cfg, databaseName := loadPostgresTestConfig(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	connections := postgres.NewConnections(cfg)
	t.Cleanup(func() {
		if err := connections.Close(); err != nil {
			t.Errorf("no se pudo cerrar el pool de pruebas: %v", err)
		}
	})
	db, err := connections.Database(ctx, databaseName)
	if err != nil {
		t.Fatalf("no se pudo conectar a PostgreSQL de pruebas: %v", err)
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	repositoryDatabase := testDatabase{db: db}

	var random [12]byte
	if _, err := rand.Read(random[:]); err != nil {
		t.Fatalf("no se pudo generar el nombre del esquema: %v", err)
	}
	schema := "test_" + hex.EncodeToString(random[:])
	if _, err := db.ExecContext(ctx, `CREATE SCHEMA "`+schema+`"`); err != nil {
		t.Fatalf("no se pudo crear el esquema de pruebas: %v", err)
	}
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cleanupCancel()
		if _, err := db.ExecContext(cleanupCtx, `DROP SCHEMA "`+schema+`" CASCADE`); err != nil {
			t.Errorf("no se pudo eliminar el esquema temporal %s: %v", schema, err)
		}
	})
	if _, err := db.ExecContext(ctx, `SET search_path TO "`+schema+`"`); err != nil {
		t.Fatalf("no se pudo seleccionar el esquema de pruebas: %v", err)
	}
	schemaSQL, err := os.ReadFile(filepath.Join("internal", "infrastructure", "postgres", "schema.sql"))
	if err != nil {
		t.Fatalf("no se pudo leer el esquema: %v", err)
	}
	if _, err := db.ExecContext(ctx, string(schemaSQL)); err != nil {
		t.Fatalf("no se pudo aplicar el esquema de pruebas: %v", err)
	}
	migrationSQL, err := os.ReadFile(filepath.Join("migration", "001_uuid_identifiers.sql"))
	if err != nil {
		t.Fatalf("no se pudo leer la migración de UUID: %v", err)
	}
	if _, err := db.ExecContext(ctx, string(migrationSQL)); err != nil {
		t.Fatalf("no se pudo aplicar la migración de UUID: %v", err)
	}

	userRepository := postgres.NewUserRepository(repositoryDatabase)
	users := application.NewUserService(userRepository)
	user, err := users.Create(ctx, "Ana", "ana@example.com")
	if err != nil {
		t.Fatalf("no se pudo guardar el usuario: %v", err)
	}
	storedUser, err := users.GetByUuid(ctx, user.Uuid)
	if err != nil || storedUser != user {
		t.Fatalf("no se pudo recuperar el usuario: %+v, %v", storedUser, err)
	}
	repo := postgres.NewPurchaseRepository(repositoryDatabase)
	service := application.NewPurchaseService(repo)
	items := []domain.PurchaseItem{
		{Name: "Camisa", Size: "M", Color: "Azul", Quantity: 2, UnitPriceMinor: 1200},
		{Name: "Pantalón", Size: "L", Color: "Negro", Quantity: 1, UnitPriceMinor: 2000},
	}
	if _, err := service.Create(ctx, "33333333-3333-4333-8333-333333333333", "PEN", items); !errors.Is(err, application.ErrUserNotFound) {
		t.Fatalf("se esperaba rechazar al usuario inexistente: %v", err)
	}
	purchase, err := service.Create(ctx, user.Uuid, "PEN", items)
	if err != nil {
		t.Fatalf("no se pudo guardar la compra: %v", err)
	}
	stored, err := service.GetByUuid(ctx, user.Uuid, purchase.Uuid)
	if err != nil || len(stored.Items) != 2 || stored.Items[1].Name != "Pantalón" || !stored.CreatedAt.Equal(purchase.CreatedAt) {
		t.Fatalf("compra recuperada incorrectamente: %+v, %v", stored, err)
	}
	if _, err := service.GetByUuid(ctx, "44444444-4444-4444-8444-444444444444", purchase.Uuid); !errors.Is(err, application.ErrPurchaseNotFound) {
		t.Fatalf("se esperaba rechazar la consulta de otro usuario: %v", err)
	}
	list, err := service.List(ctx, user.Uuid, 1, 0)
	if err != nil || len(list) != 1 || list[0].Uuid != purchase.Uuid || len(list[0].Items) != 2 {
		t.Fatalf("listado incorrecto: %+v, %v", list, err)
	}
	list, err = service.List(ctx, user.Uuid, 1, 1)
	if err != nil || len(list) != 0 {
		t.Fatalf("la segunda página debía estar vacía: %+v, %v", list, err)
	}

	invalid := purchase
	invalid.Currency = "USD"
	invalid.Items = []domain.PurchaseItem{items[0], {Name: "Prenda", Size: "M", Color: "Azul", Quantity: 1, UnitPriceMinor: -1}}
	if _, err := repo.Update(ctx, invalid); err == nil {
		t.Fatal("la actualización inválida debía fallar")
	}
	stored, err = service.GetByUuid(ctx, user.Uuid, purchase.Uuid)
	if err != nil || stored.Currency != "PEN" || len(stored.Items) != 2 {
		t.Fatalf("la actualización fallida debía revertirse: %+v, %v", stored, err)
	}
	updated, err := service.Update(ctx, user.Uuid, purchase.Uuid, "USD", items[:1])
	if err != nil || updated.Currency != "USD" || !updated.CreatedAt.Equal(purchase.CreatedAt) {
		t.Fatalf("actualización incorrecta: %+v, %v", updated, err)
	}
	if err := service.Delete(ctx, user.Uuid, purchase.Uuid); err != nil {
		t.Fatalf("no se pudo eliminar la compra: %v", err)
	}
	if _, err := service.GetByUuid(ctx, user.Uuid, purchase.Uuid); !errors.Is(err, application.ErrPurchaseNotFound) {
		t.Fatalf("la compra eliminada no debería existir: %v", err)
	}

	handler := httptransport.NewHandler(users, service)
	body := `{"currency":"PEN","items":[{"name":"Camisa","size":"M","color":"Azul","quantity":2,"unit_price_minor":1200}]}`
	response := requestPurchase(t, handler, http.MethodPost, "/users/"+user.Uuid+"/purchases", body, http.StatusCreated)
	var created dto.PurchaseResponse
	if err := json.Unmarshal(response.Body.Bytes(), &created); err != nil || created.TotalMinor != 2400 || created.Uuid == "" {
		t.Fatalf("respuesta de creación inesperada: %+v, %v", created, err)
	}
	userRepository = postgres.NewUserRepository(repositoryDatabase)
	repo = postgres.NewPurchaseRepository(repositoryDatabase)
	handler = httptransport.NewHandler(application.NewUserService(userRepository), application.NewPurchaseService(repo))
	response = requestPurchase(t, handler, http.MethodGet, "/users/"+user.Uuid+"/purchases/"+created.Uuid, "", http.StatusOK)
	var fetched dto.PurchaseResponse
	if err := json.Unmarshal(response.Body.Bytes(), &fetched); err != nil || fetched.Uuid != created.Uuid || fetched.TotalMinor != 2400 {
		t.Fatalf("la compra no persistió al reconstruir el servicio: %+v, %v", fetched, err)
	}
	requestPurchase(t, handler, http.MethodDelete, "/users/"+user.Uuid+"/purchases/"+created.Uuid, "", http.StatusNoContent)
}
