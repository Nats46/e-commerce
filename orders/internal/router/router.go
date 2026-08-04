package router

import (
	"orders/internal/handler"
	"orders/internal/middleware"

	"github.com/gin-gonic/gin"
)

type Router struct {
	handler *handler.Handler
}

func NewRouter(handler *handler.Handler) *Router {
	return &Router{handler: handler}
}

func (r *Router) Init(g *gin.Engine) {
	authenticated := g.Group("", middleware.AuthMiddleware())

	authenticated.POST("/orders", r.handler.Create)
	authenticated.GET("/orders", r.handler.GetMyOrders)
	authenticated.GET("/orders/:id", r.handler.GetByID)
	authenticated.PUT("/orders/:id/cancel", r.handler.Cancel)

	admin := g.Group("", middleware.AuthMiddleware(), middleware.RequireAdminOrSales())
	admin.PATCH("/orders/:id/status", r.handler.UpdateStatus)
	admin.GET("/admin/orders", r.handler.GetAllOrders)
}
