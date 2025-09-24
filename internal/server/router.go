package server

import (
	"github.com/gin-gonic/gin"
	http_handler "example.com/platform/bootup/internal/handler/http"
)

func SetupRouter(r *gin.Engine, h *http_handler.Handler, m *Middleware) {
	api := r.Group("/api/v1")

	r.POST("/ping-post", h.Ping)
	r.GET("/ping", h.Ping)
	{
		// user
		order := api.Group("/order")
		{
			order.POST("", h.CreateOrder)
			order.GET("/:id", h.GetOrder)
		}
		voucher := api.Group("/voucher")
		{
			voucher.POST("", h.CreateVoucher)
			voucher.GET("/:id", h.GetVoucher)
		}
	}
}
