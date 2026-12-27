package domain

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

var ErrInvalidPurchase = errors.New("compra inválida")

type PurchaseItem struct {
	Name           string
	Size           string
	Color          string
	Quantity       int
	UnitPriceMinor int64
}

type Purchase struct {
	ID        string
	UserID    string
	Currency  string
	Items     []PurchaseItem
	CreatedAt time.Time
}

func NewPurchase(id, userID, currency string, items []PurchaseItem, createdAt time.Time) (Purchase, error) {
	id = strings.TrimSpace(id)
	userID = strings.TrimSpace(userID)
	currency = strings.TrimSpace(currency)
	if id == "" || userID == "" || len(currency) != 3 || len(items) == 0 || len(items) > 100 {
		return Purchase{}, ErrInvalidPurchase
	}
	for _, c := range currency {
		if c < 'A' || c > 'Z' {
			return Purchase{}, ErrInvalidPurchase
		}
	}

	cleanItems := make([]PurchaseItem, len(items))
	for i, item := range items {
		item.Name = strings.TrimSpace(item.Name)
		item.Size = strings.TrimSpace(item.Size)
		item.Color = strings.TrimSpace(item.Color)
		if !validText(item.Name, 200) || !validText(item.Size, 50) || !validText(item.Color, 50) ||
			item.Quantity < 1 || item.Quantity > 10000 || item.UnitPriceMinor < 0 || item.UnitPriceMinor > 1000000000 {
			return Purchase{}, ErrInvalidPurchase
		}
		cleanItems[i] = item
	}
	return Purchase{ID: id, UserID: userID, Currency: currency, Items: cleanItems, CreatedAt: createdAt}, nil
}

func validText(value string, maxLength int) bool {
	return value != "" && utf8.ValidString(value) && utf8.RuneCountInString(value) <= maxLength && !strings.ContainsRune(value, 0)
}
