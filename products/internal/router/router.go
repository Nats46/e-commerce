package router

import (
	"products/internal/handler"
	"products/internal/middleware"

	"github.com/gin-gonic/gin"
)

type Router struct {
	handler *handler.Handler
}

func NewRouter(handler *handler.Handler) *Router {
	return &Router{
		handler: handler,
	}
}

func (r *Router) Init(g *gin.Engine) {
	// Public routes
	g.GET("/products", r.handler.GetAll)
	g.GET("/products/:id", r.handler.GetByID)

	// Protected routes (Admin or Sales only)
	protected := g.Group("/products", middleware.AuthMiddleware(), middleware.RequireAdminOrSales())
	{
		protected.POST("", r.handler.Create)
		protected.PUT("/:id", r.handler.Update)
		protected.DELETE("/:id", r.handler.Delete)
	}
}
