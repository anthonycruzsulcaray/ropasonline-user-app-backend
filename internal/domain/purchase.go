package domain

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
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
	Uuid      string
	UserUuid  string
	Currency  string
	Items     []PurchaseItem
	CreatedAt time.Time
}

func NewPurchase(purchaseUuid, userUuid, currency string, items []PurchaseItem, createdAt time.Time) (Purchase, error) {
	purchaseUuid = strings.TrimSpace(purchaseUuid)
	userUuid = strings.TrimSpace(userUuid)
	currency = strings.TrimSpace(currency)
	parsedPurchaseUuid, err := uuid.Parse(purchaseUuid)
	if err != nil || parsedPurchaseUuid.String() != purchaseUuid {
		return Purchase{}, ErrInvalidPurchase
	}
	parsedUserUuid, err := uuid.Parse(userUuid)
	if err != nil || parsedUserUuid.String() != userUuid {
		return Purchase{}, ErrInvalidPurchase
	}
	if len(currency) != 3 || len(items) == 0 || len(items) > 100 {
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
	return Purchase{Uuid: purchaseUuid, UserUuid: userUuid, Currency: currency, Items: cleanItems, CreatedAt: createdAt}, nil
}

func validText(value string, maxLength int) bool {
	return value != "" && utf8.ValidString(value) && utf8.RuneCountInString(value) <= maxLength && !strings.ContainsRune(value, 0)
}
