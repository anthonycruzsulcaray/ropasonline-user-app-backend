package handlers

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/application"
	"github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/domain"
	"github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/transport/http/dto"
)

type PurchaseService interface {
	Create(ctx context.Context, userUuid, currency string, items []domain.PurchaseItem) (domain.Purchase, error)
	GetByUuid(ctx context.Context, userUuid, purchaseUuid string) (domain.Purchase, error)
	List(ctx context.Context, userUuid string, limit, offset int) ([]domain.Purchase, error)
	Update(ctx context.Context, userUuid, purchaseUuid, currency string, items []domain.PurchaseItem) (domain.Purchase, error)
	Delete(ctx context.Context, userUuid, purchaseUuid string) error
}

type PurchaseHandler struct {
	purchases PurchaseService
}

func NewPurchaseHandler(purchases PurchaseService) *PurchaseHandler {
	return &PurchaseHandler{purchases: purchases}
}

func ValidatePurchaseIDs(c *gin.Context) {
	if !validUuid(c.Param("user_uuid")) || (c.Param("purchase_uuid") != "" && !validUuid(c.Param("purchase_uuid"))) {
		http.NotFound(c.Writer, c.Request)
		c.Abort()
		return
	}
	c.Next()
}

func purchaseQuery(c *gin.Context, allowQuery bool) (url.Values, bool) {
	query, err := url.ParseQuery(c.Request.URL.RawQuery)
	if err != nil {
		http.Error(c.Writer, "parámetros de consulta inválidos", http.StatusBadRequest)
		return nil, false
	}
	if !allowQuery && len(query) != 0 {
		http.Error(c.Writer, "parámetros de consulta no permitidos", http.StatusBadRequest)
		return nil, false
	}
	return query, true
}

func (h *PurchaseHandler) Save(c *gin.Context) {
	if _, ok := purchaseQuery(c, false); !ok {
		return
	}
	var request dto.PurchaseRequest
	if !decodeJSON(c.Writer, c.Request, &request) {
		return
	}
	items := make([]domain.PurchaseItem, len(request.Items))
	for i, item := range request.Items {
		if item.Quantity == nil || item.UnitPriceMinor == nil {
			http.Error(c.Writer, "quantity y unit_price_minor son obligatorios", http.StatusBadRequest)
			return
		}
		items[i] = domain.PurchaseItem{Name: item.Name, Size: item.Size, Color: item.Color,
			Quantity: *item.Quantity, UnitPriceMinor: *item.UnitPriceMinor}
	}
	var purchase domain.Purchase
	var err error
	status := http.StatusCreated
	if c.Request.Method == http.MethodPost {
		purchase, err = h.purchases.Create(c.Request.Context(), c.Param("user_uuid"), request.Currency, items)
	} else {
		status = http.StatusOK
		purchase, err = h.purchases.Update(c.Request.Context(), c.Param("user_uuid"), c.Param("purchase_uuid"), request.Currency, items)
	}
	if handlePurchaseError(c.Writer, err) {
		return
	}
	c.JSON(status, purchaseResponse(purchase))
}

func (h *PurchaseHandler) Get(c *gin.Context) {
	if _, ok := purchaseQuery(c, false); !ok {
		return
	}
	purchase, err := h.purchases.GetByUuid(c.Request.Context(), c.Param("user_uuid"), c.Param("purchase_uuid"))
	if handlePurchaseError(c.Writer, err) {
		return
	}
	c.JSON(http.StatusOK, purchaseResponse(purchase))
}

func (h *PurchaseHandler) Delete(c *gin.Context) {
	if _, ok := purchaseQuery(c, false); !ok {
		return
	}
	if handlePurchaseError(c.Writer, h.purchases.Delete(c.Request.Context(), c.Param("user_uuid"), c.Param("purchase_uuid"))) {
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *PurchaseHandler) List(c *gin.Context) {
	query, ok := purchaseQuery(c, true)
	if !ok {
		return
	}
	for key, values := range query {
		if (key != "limit" && key != "offset") || len(values) != 1 {
			http.Error(c.Writer, "parámetros de consulta inválidos", http.StatusBadRequest)
			return
		}
	}
	limit, offset := 20, 0
	var err error
	if query.Has("limit") {
		limit, err = strconv.Atoi(query.Get("limit"))
		if err != nil || limit < 1 || limit > 100 {
			http.Error(c.Writer, "limit debe estar entre 1 y 100", http.StatusBadRequest)
			return
		}
	}
	if query.Has("offset") {
		offset, err = strconv.Atoi(query.Get("offset"))
		if err != nil || offset < 0 || offset > 10000 {
			http.Error(c.Writer, "offset debe estar entre 0 y 10000", http.StatusBadRequest)
			return
		}
	}
	purchases, err := h.purchases.List(c.Request.Context(), c.Param("user_uuid"), limit, offset)
	if handlePurchaseError(c.Writer, err) {
		return
	}
	response := make([]dto.PurchaseResponse, 0, len(purchases))
	for _, purchase := range purchases {
		response = append(response, purchaseResponse(purchase))
	}
	c.JSON(http.StatusOK, response)
}

func purchaseResponse(purchase domain.Purchase) dto.PurchaseResponse {
	response := dto.PurchaseResponse{Uuid: purchase.Uuid, UserUuid: purchase.UserUuid, Currency: purchase.Currency,
		CreatedAt: purchase.CreatedAt, Items: make([]dto.PurchaseItemResponse, 0, len(purchase.Items))}
	for _, item := range purchase.Items {
		response.Items = append(response.Items, dto.PurchaseItemResponse{Name: item.Name, Size: item.Size,
			Color: item.Color, Quantity: item.Quantity, UnitPriceMinor: item.UnitPriceMinor})
		response.TotalMinor += int64(item.Quantity) * item.UnitPriceMinor
	}
	return response
}

func handlePurchaseError(w http.ResponseWriter, err error) bool {
	if err == nil {
		return false
	}
	switch {
	case errors.Is(err, domain.ErrInvalidPurchase):
		http.Error(w, "datos de compra inválidos", http.StatusBadRequest)
	case errors.Is(err, application.ErrUserNotFound), errors.Is(err, application.ErrPurchaseNotFound):
		http.Error(w, "recurso no encontrado", http.StatusNotFound)
	default:
		slog.Error("error al procesar compra", "error", err)
		http.Error(w, "error interno del servidor", http.StatusInternalServerError)
	}
	return true
}

func validUuid(userUuid string) bool {
	if userUuid == "" || !utf8.ValidString(userUuid) || strings.TrimSpace(userUuid) != userUuid {
		return false
	}
	parsedUuid, err := uuid.Parse(userUuid)
	if err != nil || parsedUuid.String() != userUuid {
		return false
	}
	return true
}
