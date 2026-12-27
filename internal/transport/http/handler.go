package httptransport

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/transport/http/dto"
	endpointhandlers "github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/transport/http/handlers"
)

type UserService = endpointhandlers.UserService
type PurchaseService = endpointhandlers.PurchaseService

type Handler struct{}

func (h *Handler) health(c *gin.Context) {
	c.JSON(http.StatusOK, dto.HealthResponse{Status: "ok"})
}

func NewHandler(users UserService, purchases PurchaseService) http.Handler {
	handler := &Handler{}
	userHandler := endpointhandlers.NewUserHandler(users)
	purchaseHandler := endpointhandlers.NewPurchaseHandler(purchases)
	router := gin.New()
	router.RedirectTrailingSlash = false
	router.HandleMethodNotAllowed = true
	router.NoRoute(func(c *gin.Context) {
		http.NotFound(c.Writer, c.Request)
	})
	router.GET("/healthz", handler.health)

	usersGroup := router.Group("/users")
	usersGroup.POST("", userHandler.Create)
	usersGroup.GET("/:user_uuid", userHandler.GetByUuid)

	purchasesGroup := usersGroup.Group("/:user_uuid/purchases", endpointhandlers.ValidatePurchaseIDs)
	purchasesGroup.POST("", purchaseHandler.Save)
	purchasesGroup.GET("", purchaseHandler.List)
	purchasesGroup.GET("/:purchase_uuid", purchaseHandler.Get)
	purchasesGroup.PUT("/:purchase_uuid", purchaseHandler.Save)
	purchasesGroup.DELETE("/:purchase_uuid", purchaseHandler.Delete)
	return router
}
