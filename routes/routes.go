package routes

import (
	"net/http"
	"time"

	"payment-api/handlers"
	"payment-api/middleware"
	"payment-api/ws"

	"github.com/gin-gonic/gin"
)

func Setup(r *gin.Engine, hub *ws.Hub) {
	r.Use(middleware.RateLimit(120, time.Minute))
	r.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Payment API",
			"health":  "/health",
			"docs":    "Authorization: Bearer <token> em /api/v1/*",
		})
	})
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	r.GET("/auth/token", handlers.IssueToken)
	r.POST("/auth/token", handlers.IssueToken)
	r.GET("/ws", handlers.WSHandler(hub))
	r.POST("/webhook", handlers.Webhook)

	v1 := r.Group("/api/v1")
	v1.Use(middleware.AuthRequired())
	{
		v1.POST("/payments", handlers.CreatePayment)
		v1.GET("/payments", handlers.ListPayments)
		v1.GET("/payments/:id", handlers.GetPayment)
		v1.PATCH("/payments/:id/status", handlers.UpdateStatus)
		v1.POST("/payments/:id/refund", handlers.Refund)
	}
}
