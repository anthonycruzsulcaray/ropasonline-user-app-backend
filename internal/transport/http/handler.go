package httptransport

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/application"
	"github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/domain"
	"github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/transport/http/dto"
)

type UserService interface {
	Create(ctx context.Context, name, email string) (domain.User, error)
	GetByID(ctx context.Context, id string) (domain.User, error)
}

type Handler struct {
	users     UserService
	purchases PurchaseService
}

func NewHandler(users UserService, purchases PurchaseService) http.Handler {
	handler := &Handler{users: users, purchases: purchases}
	router := gin.New()
	router.RedirectTrailingSlash = false
	router.HandleMethodNotAllowed = true
	router.NoRoute(func(c *gin.Context) {
		http.NotFound(c.Writer, c.Request)
	})
	router.NoMethod(methodNotAllowed)
	router.GET("/healthz", handler.health)
	usersGroup := router.Group("/users")
	usersGroup.POST("", handler.createUser)
	usersGroup.GET("/:user_id", handler.userByID)
	purchasesGroup := usersGroup.Group("/:user_id/purchases", validatePurchaseIDs)
	purchasesGroup.POST("", handler.savePurchase)
	purchasesGroup.GET("", handler.listPurchases)
	purchasesGroup.GET("/:purchase_id", handler.getPurchase)
	purchasesGroup.PUT("/:purchase_id", handler.savePurchase)
	purchasesGroup.DELETE("/:purchase_id", handler.deletePurchase)
	return router
}

func methodNotAllowed(c *gin.Context) {
	parts := strings.Split(c.Request.URL.Path, "/")
	if len(parts) >= 4 && parts[1] == "users" && parts[3] == "purchases" {
		allow := c.Writer.Header().Get("Allow")
		c.Writer.Header().Del("Allow")
		if !validID(parts[2]) || (len(parts) == 5 && !validID(parts[4])) {
			http.NotFound(c.Writer, c.Request)
			return
		}
		if _, ok := purchaseQuery(c, len(parts) == 4); !ok {
			return
		}
		c.Header("Allow", allow)
		http.Error(c.Writer, "método no permitido", http.StatusMethodNotAllowed)
	} else {
		http.Error(c.Writer, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (h *Handler) health(c *gin.Context) {
	c.JSON(http.StatusOK, dto.HealthResponse{Status: "ok"})
}

func (h *Handler) createUser(c *gin.Context) {
	var request dto.UserRequest
	if !decodeJSON(c.Writer, c.Request, &request) {
		return
	}

	user, err := h.users.Create(c.Request.Context(), request.Name, request.Email)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidUser) {
			http.Error(c.Writer, "invalid user", http.StatusBadRequest)
			return
		}
		slog.Error("error al crear usuario", "error", err)
		http.Error(c.Writer, "error interno del servidor", http.StatusInternalServerError)
		return
	}
	c.JSON(http.StatusCreated, dto.UserResponse{ID: user.ID, Name: user.Name, Email: user.Email})
}

func (h *Handler) userByID(c *gin.Context) {
	id := c.Param("user_id")
	if !validID(id) {
		http.NotFound(c.Writer, c.Request)
		return
	}
	user, err := h.users.GetByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, application.ErrUserNotFound) {
			http.NotFound(c.Writer, c.Request)
			return
		}
		slog.Error("error al consultar usuario", "error", err)
		http.Error(c.Writer, "error interno del servidor", http.StatusInternalServerError)
		return
	}
	c.JSON(http.StatusOK, dto.UserResponse{ID: user.ID, Name: user.Name, Email: user.Email})
}

func decodeJSON(w http.ResponseWriter, r *http.Request, target interface{}) bool {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		http.Error(w, "cuerpo JSON inválido", http.StatusBadRequest)
		return false
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		http.Error(w, "el cuerpo debe contener un único objeto JSON", http.StatusBadRequest)
		return false
	}
	return true
}
