package handlers

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/application"
	"github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/domain"
	"github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/transport/http/dto"
)

type UserService interface {
	Create(ctx context.Context, name, email string) (domain.User, error)
	GetByUuid(ctx context.Context, userUuid string) (domain.User, error)
}

type UserHandler struct {
	users UserService
}

func NewUserHandler(users UserService) *UserHandler {
	return &UserHandler{users: users}
}

func (h *UserHandler) Create(c *gin.Context) {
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
	c.JSON(http.StatusCreated, dto.UserResponse{Uuid: user.Uuid, Name: user.Name, Email: user.Email})
}

func (h *UserHandler) GetByUuid(c *gin.Context) {
	userUuid := c.Param("user_uuid")
	if !validUuid(userUuid) {
		http.NotFound(c.Writer, c.Request)
		return
	}
	user, err := h.users.GetByUuid(c.Request.Context(), userUuid)
	if err != nil {
		if errors.Is(err, application.ErrUserNotFound) {
			http.NotFound(c.Writer, c.Request)
			return
		}
		slog.Error("error al consultar usuario", "error", err)
		http.Error(c.Writer, "error interno del servidor", http.StatusInternalServerError)
		return
	}
	c.JSON(http.StatusOK, dto.UserResponse{Uuid: user.Uuid, Name: user.Name, Email: user.Email})
}
