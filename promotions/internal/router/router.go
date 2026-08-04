package router

import (
	"promotions/internal/handler"
	"promotions/internal/middleware"

	"github.com/gin-gonic/gin"
)

type Router struct {
	handler *handler.Handler
}

func NewRouter(handler *handler.Handler) *Router {
	return &Router{handler: handler}
}

func (r *Router) Init(g *gin.Engine) {
	adminOrSales := g.Group("", middleware.AuthMiddleware(), middleware.RequireAdminOrSales())

	coupons := adminOrSales.Group("/coupons")
	coupons.POST("", r.handler.CreateCoupon)
	coupons.GET("", r.handler.GetAllCoupons)
	coupons.GET("/:code", r.handler.GetCouponByCode)
	coupons.PUT("/:id", r.handler.UpdateCoupon)
	coupons.DELETE("/:id", r.handler.DeleteCoupon)

	authenticated := g.Group("", middleware.AuthMiddleware())
	authenticated.POST("/coupons/validate", r.handler.ValidateCoupon)

	campaigns := adminOrSales.Group("/campaigns")
	campaigns.POST("", r.handler.CreateCampaign)
	campaigns.GET("", r.handler.GetAllCampaigns)
	campaigns.GET("/:id", r.handler.GetCampaignByID)
	campaigns.PUT("/:id", r.handler.UpdateCampaign)
	campaigns.DELETE("/:id", r.handler.DeleteCampaign)

	g.GET("/campaigns/active", r.handler.GetActiveCampaigns)

	authenticated.POST("/promotions/calculate", r.handler.CalculateDiscount)
}
