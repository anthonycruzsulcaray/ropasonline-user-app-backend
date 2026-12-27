package dto

import "time"

type PurchaseItemRequest struct {
	Name           string `json:"name"`
	Size           string `json:"size"`
	Color          string `json:"color"`
	Quantity       *int   `json:"quantity"`
	UnitPriceMinor *int64 `json:"unit_price_minor"`
}

type PurchaseRequest struct {
	Currency string                `json:"currency"`
	Items    []PurchaseItemRequest `json:"items"`
}

type PurchaseItemResponse struct {
	Name           string `json:"name"`
	Size           string `json:"size"`
	Color          string `json:"color"`
	Quantity       int    `json:"quantity"`
	UnitPriceMinor int64  `json:"unit_price_minor"`
}

type PurchaseResponse struct {
	Uuid       string                 `json:"uuid"`
	UserUuid   string                 `json:"user_uuid"`
	Currency   string                 `json:"currency"`
	Items      []PurchaseItemResponse `json:"items"`
	TotalMinor int64                  `json:"total_minor"`
	CreatedAt  time.Time              `json:"created_at"`
}
