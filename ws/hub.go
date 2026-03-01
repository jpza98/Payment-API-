package ws

import (
	"encoding/json"
	"sync"

	"payment-api/models"

	"github.com/gorilla/websocket"
)

type client struct {
	userID string
	conn   *websocket.Conn
	send   chan []byte
}

type Hub struct {
	clients    map[*client]bool
	register   chan *client
	unregister chan *client
	broadcast  chan broadcastPayload
	mu         sync.RWMutex
}

type broadcastPayload struct {
	UserID  string
	Payment models.Payment
}

func NewHub() *Hub {
	return &Hub{
		clients:    make(map[*client]bool),
		register:   make(chan *client),
		unregister: make(chan *client),
		broadcast:  make(chan broadcastPayload, 64),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case c := <-h.register:
			h.mu.Lock()
			h.clients[c] = true
			h.mu.Unlock()

		case c := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[c]; ok {
				delete(h.clients, c)
				close(c.send)
			}
			h.mu.Unlock()

		case p := <-h.broadcast:
			msg, err := json.Marshal(map[string]interface{}{
				"type":    "payment",
				"payload": p.Payment,
			})
			if err != nil {
				continue
			}
			h.mu.RLock()
			for c := range h.clients {
				if c.userID == p.UserID {
					select {
					case c.send <- msg:
					default:
						close(c.send)
						delete(h.clients, c)
					}
				}
			}
			h.mu.RUnlock()
		}
	}
}

func (h *Hub) BroadcastPayment(userID string, payment models.Payment) {
	select {
	case h.broadcast <- broadcastPayload{UserID: userID, Payment: payment}:
	default:
	}
}

var defaultHub *Hub

func SetDefaultHub(h *Hub) { defaultHub = h }
func DefaultHub() *Hub      { return defaultHub }
func BroadcastPayment(userID string, payment models.Payment) {
	if defaultHub != nil {
		defaultHub.BroadcastPayment(userID, payment)
	}
}

func (h *Hub) Register(userID string, conn *websocket.Conn) *client {
	c := &client{userID: userID, conn: conn, send: make(chan []byte, 256)}
	h.register <- c
	return c
}

func (h *Hub) Unregister(c *client) {
	h.unregister <- c
}

func (c *client) WritePump() {
	for msg := range c.send {
		if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
			return
		}
	}
}

func (c *client) Close() {
	c.conn.Close()
}
