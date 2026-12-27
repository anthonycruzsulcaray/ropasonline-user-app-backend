package test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/application"
	"github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/domain"
	httptransport "github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/transport/http"
)

func TestCreateAndGetUser(t *testing.T) {
	service := application.NewUserService(&userRepositoryFake{users: make(map[string]domain.User)})
	handler := httptransport.NewHandler(service, nil)

	request := httptest.NewRequest(http.MethodPost, "/users", bytes.NewBufferString(
		`{"name":"Ana","email":"ana@example.com"}`,
	))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != http.StatusCreated {
		t.Fatalf("POST /users status = %d, want %d: %s", response.Code, http.StatusCreated, response.Body)
	}

	var created struct {
		Uuid string `json:"uuid"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode create response: %v", err)
	}
	if created.Uuid == "" {
		t.Fatal("create response has an empty user ID")
	}

	request = httptest.NewRequest(http.MethodGet, "/users/"+created.Uuid, nil)
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("GET /users/{id} status = %d, want %d: %s", response.Code, http.StatusOK, response.Body)
	}
}

func TestRoutingCompatibility(t *testing.T) {
	handler := newPurchaseHandler()
	tests := []struct {
		name    string
		method  string
		path    string
		status  int
		allowed []string
	}{
		{name: "salud", method: "GET", path: "/healthz", status: 200},
		{name: "método de salud", method: "POST", path: "/healthz", status: 405, allowed: []string{"GET"}},
		{name: "método de usuarios", method: "GET", path: "/users", status: 405, allowed: []string{"POST"}},
		{name: "método de usuario", method: "DELETE", path: "/users/" + testUserUuid, status: 405, allowed: []string{"GET"}},
		{name: "método de compras", method: "PATCH", path: "/users/" + testUserUuid + "/purchases", status: 405, allowed: []string{"GET", "POST"}},
		{name: "método de compra", method: "POST", path: "/users/" + testUserUuid + "/purchases/" + testPurchaseUuid, status: 405, allowed: []string{"GET", "PUT", "DELETE"}},
		{name: "consulta inválida en método no permitido", method: "PATCH", path: "/users/" + testUserUuid + "/purchases?limit=%zz", status: 405, allowed: []string{"GET", "POST"}},
		{name: "consulta no permitida en compra con método no permitido", method: "POST", path: "/users/" + testUserUuid + "/purchases/" + testPurchaseUuid + "?x=1", status: 405, allowed: []string{"GET", "PUT", "DELETE"}},
		{name: "usuario inválido", method: "GET", path: "/users/%20/purchases", status: 404},
		{name: "usuario con barra codificada", method: "GET", path: "/users/a%2Fb/purchases", status: 404},
		{name: "barra final de compras", method: "GET", path: "/users/" + testUserUuid + "/purchases/", status: 404},
		{name: "ruta inexistente", method: "GET", path: "/inexistente", status: 404},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			response := requestPurchase(t, handler, test.method, test.path, "", test.status)
			got := make(map[string]bool)
			for _, method := range strings.Split(response.Header().Get("Allow"), ",") {
				if method = strings.TrimSpace(method); method != "" {
					got[method] = true
				}
			}
			if len(got) != len(test.allowed) {
				t.Fatalf("métodos permitidos inesperados: %q", response.Header().Get("Allow"))
			}
			for _, method := range test.allowed {
				if !got[method] {
					t.Fatalf("falta el método permitido %s: %q", method, response.Header().Get("Allow"))
				}
			}
		})
	}
}
