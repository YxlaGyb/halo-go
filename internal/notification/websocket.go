package notification

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
}

type WSClient struct {
	conn      *websocket.Conn
	userID    uint
	send      chan []byte
	hub       *WSHub
	closeOnce sync.Once
}

func (c *WSClient) ReadPump(ctx context.Context) {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	c.conn.SetReadLimit(512 * 1024)
	c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		select {
		case <-ctx.Done():
			return
		default:
			_, message, err := c.conn.ReadMessage()
			if err != nil {
				if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
					log.Printf("WS client error: %v", err)
				}
				return
			}

			var msg map[string]interface{}
			if err := json.Unmarshal(message, &msg); err != nil {
				continue
			}

			if msgType, ok := msg["type"].(string); ok {
				switch msgType {
				case "ping":
					c.send <- []byte(`{"type":"pong"}`)
				case "subscribe":
					if userID, ok := msg["user_id"].(float64); ok {
						c.userID = uint(userID)
						c.hub.subscribe <- c
					}
				}
			}
		}
	}
}

func (c *WSClient) WritePump(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case <-ctx.Done():
			c.closeOnce.Do(func() {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
			})
			return
		case message, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			w, err := c.conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			w.Write(message)

			n := len(c.send)
			for i := 0; i < n; i++ {
				w.Write([]byte{'\n'})
				w.Write(<-c.send)
			}

			if err := w.Close(); err != nil {
				return
			}
		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

type WSHub struct {
	clients     map[*WSClient]bool
	broadcast   chan []byte
	register    chan *WSClient
	unregister  chan *WSClient
	subscribe   chan *WSClient
	userClients map[uint]map[*WSClient]bool
	mux         sync.RWMutex
}

func NewWSHub() *WSHub {
	return &WSHub{
		clients:     make(map[*WSClient]bool),
		broadcast:   make(chan []byte, 256),
		register:    make(chan *WSClient),
		unregister:  make(chan *WSClient),
		subscribe:   make(chan *WSClient),
		userClients: make(map[uint]map[*WSClient]bool),
	}
}

func (h *WSHub) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case client := <-h.register:
			h.mux.Lock()
			h.clients[client] = true
			h.mux.Unlock()
		case client := <-h.unregister:
			h.mux.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				if client.userID > 0 {
					delete(h.userClients[client.userID], client)
				}
				close(client.send)
			}
			h.mux.Unlock()
		case client := <-h.subscribe:
			h.mux.Lock()
			if client.userID > 0 {
				if h.userClients[client.userID] == nil {
					h.userClients[client.userID] = make(map[*WSClient]bool)
				}
				h.userClients[client.userID][client] = true
			}
			h.mux.Unlock()
		case message := <-h.broadcast:
			h.mux.RLock()
			for client := range h.clients {
				select {
				case client.send <- message:
				default:
					close(client.send)
					delete(h.clients, client)
				}
			}
			h.mux.RUnlock()
		}
	}
}

func (h *WSHub) SendToUser(userID uint, message interface{}) error {
	data, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	h.mux.RLock()
	clients := h.userClients[userID]
	h.mux.RUnlock()

	if len(clients) == 0 {
		return fmt.Errorf("user %d not connected", userID)
	}

	for client := range clients {
		select {
		case client.send <- data:
		default:
			log.Printf("failed to send to user %d", userID)
		}
	}

	return nil
}

func (h *WSHub) Broadcast(message interface{}) error {
	data, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	h.broadcast <- data
	return nil
}

type WebSocketChannel struct {
	hub *WSHub
}

func NewWebSocketChannel() *WebSocketChannel {
	return &WebSocketChannel{
		hub: NewWSHub(),
	}
}

func (w *WebSocketChannel) Name() string {
	return "websocket"
}

func (w *WebSocketChannel) Send(ctx context.Context, notification *Notification) error {
	message := map[string]interface{}{
		"type":    "notification",
		"id":      notification.ID,
		"title":   notification.Title,
		"content": notification.Content,
		"channel": notification.Channel,
		"created": notification.CreatedAt,
	}

	return w.hub.SendToUser(notification.UserID, message)
}

func (w *WebSocketChannel) GetHub() *WSHub {
	return w.hub
}

func (w *WebSocketChannel) HandleConnection(c *gin.Context) {
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}

	client := &WSClient{
		conn: conn,
		send: make(chan []byte, 256),
		hub:  w.hub,
	}

	w.hub.register <- client

	go client.WritePump(c.Request.Context())
	go client.ReadPump(c.Request.Context())
}
