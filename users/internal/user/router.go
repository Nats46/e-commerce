package user

import (
	"e-com/internal/middleware"

	"github.com/gin-gonic/gin"
)

type Router struct {
	handler *Handler
}

func NewRouter(handler *Handler) *Router {
	return &Router{
		handler: handler,
	}
}

func (r *Router) Init(g *gin.Engine) {
	auth := g.Group("/auth")
	auth.POST("/register", r.handler.Register)
	auth.POST("/login", r.handler.Login)
	auth.POST("/refresh", r.handler.Refresh)
	auth.POST("/logout", r.handler.Logout)

	users := g.Group("/users", middleware.AuthMiddleware())
	users.GET("/me", r.handler.Me)
}
