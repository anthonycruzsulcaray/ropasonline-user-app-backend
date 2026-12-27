package test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/domain"
)

func TestNewPurchase(t *testing.T) {
	item := domain.PurchaseItem{Name: " Camisa ", Size: " M ", Color: " Azul ", Quantity: 2, UnitPriceMinor: 1250}
	items := []domain.PurchaseItem{item}
	purchase, err := domain.NewPurchase(" 22222222-2222-4222-8222-222222222222 ", " 11111111-1111-4111-8111-111111111111 ", "USD", items, time.Time{})
	if err != nil {
		t.Fatalf("se esperaba una compra válida: %v", err)
	}
	if purchase.Uuid != "22222222-2222-4222-8222-222222222222" || purchase.UserUuid != "11111111-1111-4111-8111-111111111111" || purchase.Items[0].Name != "Camisa" {
		t.Fatalf("se esperaban datos normalizados: %+v", purchase)
	}
	items[0].Name = "modificada"
	if purchase.Items[0].Name != "Camisa" {
		t.Fatal("la compra no debe compartir la colección de entrada")
	}
}

func TestNewPurchaseRejectsInvalidValues(t *testing.T) {
	valid := domain.PurchaseItem{Name: "Camisa", Size: "M", Color: "Azul", Quantity: 1, UnitPriceMinor: 0}
	tests := []struct {
		name     string
		currency string
		items    []domain.PurchaseItem
	}{
		{name: "moneda en minúsculas", currency: "usd", items: []domain.PurchaseItem{valid}},
		{name: "sin prendas", currency: "USD"},
		{name: "demasiadas prendas", currency: "USD", items: make([]domain.PurchaseItem, 101)},
		{name: "nombre vacío", currency: "USD", items: []domain.PurchaseItem{{Name: " ", Size: "M", Color: "Azul", Quantity: 1}}},
		{name: "nombre demasiado largo", currency: "USD", items: []domain.PurchaseItem{{Name: strings.Repeat("a", 201), Size: "M", Color: "Azul", Quantity: 1}}},
		{name: "talla vacía", currency: "USD", items: []domain.PurchaseItem{{Name: "Camisa", Color: "Azul", Quantity: 1}}},
		{name: "cantidad cero", currency: "USD", items: []domain.PurchaseItem{{Name: "Camisa", Size: "M", Color: "Azul"}}},
		{name: "cantidad excesiva", currency: "USD", items: []domain.PurchaseItem{{Name: "Camisa", Size: "M", Color: "Azul", Quantity: 10001}}},
		{name: "precio negativo", currency: "USD", items: []domain.PurchaseItem{{Name: "Camisa", Size: "M", Color: "Azul", Quantity: 1, UnitPriceMinor: -1}}},
		{name: "precio excesivo", currency: "USD", items: []domain.PurchaseItem{{Name: "Camisa", Size: "M", Color: "Azul", Quantity: 1, UnitPriceMinor: 1000000001}}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := domain.NewPurchase("22222222-2222-4222-8222-222222222222", "11111111-1111-4111-8111-111111111111", test.currency, test.items, time.Time{})
			if !errors.Is(err, domain.ErrInvalidPurchase) {
				t.Fatalf("se esperaba ErrInvalidPurchase, recibido: %v", err)
			}
		})
	}
}
