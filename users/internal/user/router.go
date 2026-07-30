package user

import "github.com/gin-gonic/gin"

type Router struct{
	handler *Handler
}

func NewRouter(handler *Handler) *Router {
	return &Router{
		handler: handler,
	}
}

func (r *Router) Init(g *gin.Engine){
	auth := g.Group("/auth")
	auth.POST("/register",r.handler.Register)
	auth.POST("/login",r.handler.Login)
}