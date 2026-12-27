package test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/application"
	"github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/domain"
	"github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/infrastructure/memory"
	httptransport "github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/transport/http"
	"github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/transport/http/dto"
)

type purchaseRepositoryFake struct {
	purchases map[string]domain.Purchase
}

func (r *purchaseRepositoryFake) Create(_ context.Context, purchase domain.Purchase) error {
	if purchase.UserID != "user-1" {
		return application.ErrUserNotFound
	}
	r.purchases[purchase.ID] = purchase
	return nil
}

func (r *purchaseRepositoryFake) GetByID(_ context.Context, userID, id string) (domain.Purchase, error) {
	purchase, ok := r.purchases[id]
	if !ok || purchase.UserID != userID {
		return domain.Purchase{}, application.ErrPurchaseNotFound
	}
	return purchase, nil
}

func (r *purchaseRepositoryFake) List(_ context.Context, userID string, limit, offset int) ([]domain.Purchase, error) {
	result := make([]domain.Purchase, 0)
	for _, purchase := range r.purchases {
		if purchase.UserID == userID {
			result = append(result, purchase)
		}
	}
	if offset >= len(result) {
		return []domain.Purchase{}, nil
	}
	end := offset + limit
	if end > len(result) {
		end = len(result)
	}
	return result[offset:end], nil
}

func (r *purchaseRepositoryFake) Update(ctx context.Context, purchase domain.Purchase) (domain.Purchase, error) {
	old, err := r.GetByID(ctx, purchase.UserID, purchase.ID)
	if err != nil {
		return domain.Purchase{}, err
	}
	purchase.CreatedAt = old.CreatedAt
	r.purchases[purchase.ID] = purchase
	return purchase, nil
}

func (r *purchaseRepositoryFake) Delete(ctx context.Context, userID, id string) error {
	if _, err := r.GetByID(ctx, userID, id); err != nil {
		return err
	}
	delete(r.purchases, id)
	return nil
}

func newPurchaseHandler() http.Handler {
	users := application.NewUserService(memory.NewUserRepository())
	repo := &purchaseRepositoryFake{purchases: make(map[string]domain.Purchase)}
	return httptransport.NewHandler(users, application.NewPurchaseService(repo))
}

func requestPurchase(t *testing.T, handler http.Handler, method, path, body string, status int) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != status {
		t.Fatalf("%s %s: se esperaba estado %d, recibido %d: %s", method, path, status, response.Code, response.Body)
	}
	return response
}

func TestPurchaseCRUD(t *testing.T) {
	handler := newPurchaseHandler()
	const body = `{"currency":"USD","items":[{"name":"Camisa","size":"M","color":"Azul","quantity":2,"unit_price_minor":1250},{"name":"Pantalón","size":"L","color":"Negro","quantity":1,"unit_price_minor":3000}]}`
	response := requestPurchase(t, handler, http.MethodPost, "/users/user-1/purchases", body, http.StatusCreated)
	var purchase dto.PurchaseResponse
	if err := json.Unmarshal(response.Body.Bytes(), &purchase); err != nil {
		t.Fatalf("respuesta de compra inválida: %v", err)
	}
	if purchase.ID == "" || purchase.UserID != "user-1" || purchase.TotalMinor != 5500 || len(purchase.Items) != 2 || purchase.CreatedAt.IsZero() {
		t.Fatalf("compra creada inesperada: %+v", purchase)
	}
	path := "/users/user-1/purchases/" + purchase.ID
	response = requestPurchase(t, handler, http.MethodGet, path, "", http.StatusOK)
	var fetched dto.PurchaseResponse
	if err := json.Unmarshal(response.Body.Bytes(), &fetched); err != nil || fetched.ID != purchase.ID || fetched.TotalMinor != 5500 {
		t.Fatalf("consulta inesperada: %+v, error: %v", fetched, err)
	}
	response = requestPurchase(t, handler, http.MethodGet, "/users/user-1/purchases?limit=1&offset=0", "", http.StatusOK)
	var list []dto.PurchaseResponse
	if err := json.Unmarshal(response.Body.Bytes(), &list); err != nil || len(list) != 1 {
		t.Fatalf("listado inesperado: %+v, error: %v", list, err)
	}
	response = requestPurchase(t, handler, http.MethodGet, "/users/user-1/purchases?offset=1", "", http.StatusOK)
	if strings.TrimSpace(response.Body.String()) != "[]" {
		t.Fatalf("se esperaba una lista vacía: %s", response.Body)
	}
	requestPurchase(t, handler, http.MethodGet, "/users/otro/purchases/"+purchase.ID, "", http.StatusNotFound)
	requestPurchase(t, handler, http.MethodDelete, "/users/otro/purchases/"+purchase.ID, "", http.StatusNotFound)
	const updated = `{"currency":"PEN","items":[{"name":"Abrigo","size":"S","color":"Gris","quantity":1,"unit_price_minor":0}]}`
	requestPurchase(t, handler, http.MethodPut, "/users/otro/purchases/"+purchase.ID, updated, http.StatusNotFound)
	response = requestPurchase(t, handler, http.MethodPut, path, updated, http.StatusOK)
	var changed dto.PurchaseResponse
	if err := json.Unmarshal(response.Body.Bytes(), &changed); err != nil {
		t.Fatalf("respuesta actualizada inválida: %v", err)
	}
	if changed.Currency != "PEN" || changed.TotalMinor != 0 || len(changed.Items) != 1 || !changed.CreatedAt.Equal(purchase.CreatedAt) {
		t.Fatalf("actualización inesperada: %+v", changed)
	}
	requestPurchase(t, handler, http.MethodDelete, path, "", http.StatusNoContent)
	requestPurchase(t, handler, http.MethodGet, path, "", http.StatusNotFound)
	requestPurchase(t, handler, http.MethodDelete, path, "", http.StatusNotFound)
	requestPurchase(t, handler, http.MethodPost, "/users/ausente/purchases", body, http.StatusNotFound)
}

func TestPurchaseHTTPValidation(t *testing.T) {
	handler := newPurchaseHandler()
	tests := []struct {
		name, method, path, body string
		status                   int
	}{
		{name: "precio ausente", method: "POST", path: "/users/user-1/purchases", body: `{"currency":"USD","items":[{"name":"Camisa","size":"M","color":"Azul","quantity":1}]}`, status: 400},
		{name: "cantidad nula", method: "POST", path: "/users/user-1/purchases", body: `{"currency":"USD","items":[{"name":"Camisa","size":"M","color":"Azul","quantity":null,"unit_price_minor":0}]}`, status: 400},
		{name: "precio decimal", method: "POST", path: "/users/user-1/purchases", body: `{"currency":"USD","items":[{"name":"Camisa","size":"M","color":"Azul","quantity":1,"unit_price_minor":1.5}]}`, status: 400},
		{name: "atributo desconocido", method: "POST", path: "/users/user-1/purchases", body: `{"currency":"USD","items":[],"extra":1}`, status: 400},
		{name: "JSON múltiple", method: "POST", path: "/users/user-1/purchases", body: `{} {}`, status: 400},
		{name: "cuerpo grande", method: "POST", path: "/users/user-1/purchases", body: `{"currency":"` + strings.Repeat("A", 1<<20) + `"}`, status: 400},
		{name: "límite cero", method: "GET", path: "/users/user-1/purchases?limit=0", status: 400},
		{name: "límite excesivo", method: "GET", path: "/users/user-1/purchases?limit=101", status: 400},
		{name: "offset negativo", method: "GET", path: "/users/user-1/purchases?offset=-1", status: 400},
		{name: "offset excesivo", method: "GET", path: "/users/user-1/purchases?offset=10001", status: 400},
		{name: "parámetro repetido", method: "GET", path: "/users/user-1/purchases?limit=1&limit=2", status: 400},
		{name: "parámetro desconocido", method: "GET", path: "/users/user-1/purchases?otro=1", status: 400},
		{name: "parámetro mal codificado", method: "GET", path: "/users/user-1/purchases?limit=%zz", status: 400},
		{name: "método no permitido", method: "PATCH", path: "/users/user-1/purchases", status: 405},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			requestPurchase(t, handler, test.method, test.path, test.body, test.status)
		})
	}
}

func TestPurchaseMaximumTotal(t *testing.T) {
	items := make([]domain.PurchaseItem, 100)
	for i := range items {
		items[i] = domain.PurchaseItem{Name: "Prenda", Size: "M", Color: "Azul", Quantity: 10000, UnitPriceMinor: 1000000000}
	}
	repo := &purchaseRepositoryFake{purchases: make(map[string]domain.Purchase)}
	service := application.NewPurchaseService(repo)
	purchase, err := service.Create(context.Background(), "user-1", "USD", items)
	if err != nil {
		t.Fatalf("se esperaban límites válidos: %v", err)
	}
	if purchase.CreatedAt.After(time.Now()) {
		t.Fatal("la fecha de creación no debe estar en el futuro")
	}
	handler := httptransport.NewHandler(application.NewUserService(memory.NewUserRepository()), service)
	response := requestPurchase(t, handler, http.MethodGet, "/users/user-1/purchases/"+purchase.ID, "", http.StatusOK)
	if !bytes.Contains(response.Body.Bytes(), []byte(`"total_minor":1000000000000000`)) {
		t.Fatalf("el total máximo es incorrecto: %s", response.Body)
	}
}
