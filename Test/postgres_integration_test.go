package test

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/application"
	"github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/domain"
	"github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/infrastructure/config"
	"github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/infrastructure/postgres"
	httptransport "github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/transport/http"
	"github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/transport/http/dto"
)

func TestPostgresPurchasePersistence(t *testing.T) {
	t.Chdir("..")
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("configuración de PostgreSQL de pruebas inválida: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	db, err := postgres.Open(ctx, cfg)
	if err != nil {
		t.Fatalf("no se pudo conectar a PostgreSQL de pruebas: %v", err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("no se pudo cerrar el pool de pruebas: %v", err)
		}
	})
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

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

	users := application.NewUserService(postgres.NewUserRepository(db))
	user, err := users.Create(ctx, "Ana", "ana@example.com")
	if err != nil {
		t.Fatalf("no se pudo guardar el usuario: %v", err)
	}
	storedUser, err := users.GetByID(ctx, user.ID)
	if err != nil || storedUser != user {
		t.Fatalf("no se pudo recuperar el usuario: %+v, %v", storedUser, err)
	}
	repo := postgres.NewPurchaseRepository(db)
	service := application.NewPurchaseService(repo)
	items := []domain.PurchaseItem{
		{Name: "Camisa", Size: "M", Color: "Azul", Quantity: 2, UnitPriceMinor: 1200},
		{Name: "Pantalón", Size: "L", Color: "Negro", Quantity: 1, UnitPriceMinor: 2000},
	}
	if _, err := service.Create(ctx, "ausente", "PEN", items); !errors.Is(err, application.ErrUserNotFound) {
		t.Fatalf("se esperaba rechazar al usuario inexistente: %v", err)
	}
	purchase, err := service.Create(ctx, user.ID, "PEN", items)
	if err != nil {
		t.Fatalf("no se pudo guardar la compra: %v", err)
	}
	stored, err := service.GetByID(ctx, user.ID, purchase.ID)
	if err != nil || len(stored.Items) != 2 || stored.Items[1].Name != "Pantalón" || !stored.CreatedAt.Equal(purchase.CreatedAt) {
		t.Fatalf("compra recuperada incorrectamente: %+v, %v", stored, err)
	}
	if _, err := service.GetByID(ctx, "otro", purchase.ID); !errors.Is(err, application.ErrPurchaseNotFound) {
		t.Fatalf("se esperaba rechazar la consulta de otro usuario: %v", err)
	}
	list, err := service.List(ctx, user.ID, 1, 0)
	if err != nil || len(list) != 1 || list[0].ID != purchase.ID || len(list[0].Items) != 2 {
		t.Fatalf("listado incorrecto: %+v, %v", list, err)
	}
	list, err = service.List(ctx, user.ID, 1, 1)
	if err != nil || len(list) != 0 {
		t.Fatalf("la segunda página debía estar vacía: %+v, %v", list, err)
	}

	invalid := purchase
	invalid.Currency = "USD"
	invalid.Items = []domain.PurchaseItem{items[0], {Name: "Prenda", Size: "M", Color: "Azul", Quantity: 1, UnitPriceMinor: -1}}
	if _, err := repo.Update(ctx, invalid); err == nil {
		t.Fatal("la actualización inválida debía fallar")
	}
	stored, err = service.GetByID(ctx, user.ID, purchase.ID)
	if err != nil || stored.Currency != "PEN" || len(stored.Items) != 2 {
		t.Fatalf("la actualización fallida debía revertirse: %+v, %v", stored, err)
	}
	updated, err := service.Update(ctx, user.ID, purchase.ID, "USD", items[:1])
	if err != nil || updated.Currency != "USD" || !updated.CreatedAt.Equal(purchase.CreatedAt) {
		t.Fatalf("actualización incorrecta: %+v, %v", updated, err)
	}
	if err := service.Delete(ctx, user.ID, purchase.ID); err != nil {
		t.Fatalf("no se pudo eliminar la compra: %v", err)
	}
	if _, err := service.GetByID(ctx, user.ID, purchase.ID); !errors.Is(err, application.ErrPurchaseNotFound) {
		t.Fatalf("la compra eliminada no debería existir: %v", err)
	}

	handler := httptransport.NewHandler(users, service)
	body := `{"currency":"PEN","items":[{"name":"Camisa","size":"M","color":"Azul","quantity":2,"unit_price_minor":1200}]}`
	response := requestPurchase(t, handler, http.MethodPost, "/users/"+user.ID+"/purchases", body, http.StatusCreated)
	var created dto.PurchaseResponse
	if err := json.Unmarshal(response.Body.Bytes(), &created); err != nil || created.TotalMinor != 2400 || created.ID == "" {
		t.Fatalf("respuesta de creación inesperada: %+v, %v", created, err)
	}
	handler = httptransport.NewHandler(
		application.NewUserService(postgres.NewUserRepository(db)),
		application.NewPurchaseService(postgres.NewPurchaseRepository(db)),
	)
	response = requestPurchase(t, handler, http.MethodGet, "/users/"+user.ID+"/purchases/"+created.ID, "", http.StatusOK)
	var fetched dto.PurchaseResponse
	if err := json.Unmarshal(response.Body.Bytes(), &fetched); err != nil || fetched.ID != created.ID || fetched.TotalMinor != 2400 {
		t.Fatalf("la compra no persistió al reconstruir el servicio: %+v, %v", fetched, err)
	}
	requestPurchase(t, handler, http.MethodDelete, "/users/"+user.ID+"/purchases/"+created.ID, "", http.StatusNoContent)
}
