package handlers

import (
	"net/http"

	"payment-api/internal/response"
	"payment-api/middleware"
	"payment-api/ws"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}

func WSHandler(hub *ws.Hub) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenStr := c.Query("token")
		if tokenStr == "" {
			response.Unauthorized(c)
			return
		}
		token, claims, err := middleware.ParseToken(tokenStr)
		if err != nil || !token.Valid {
			response.Unauthorized(c)
			return
		}
		userID := claims.Subject

		conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
		if err != nil {
			return
		}
		client := hub.Register(userID, conn)
		go client.WritePump()
		defer func() {
			hub.Unregister(client)
			client.Close()
		}()
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				return
			}
		}
	}
}
