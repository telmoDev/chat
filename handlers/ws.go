package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/telmoDev/chat/client"
	"github.com/telmoDev/chat/hub"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin:     func(r *http.Request) bool { return true },
}

func WsHandler(h *hub.Hub) gin.HandlerFunc {
	return func(c *gin.Context) {
		room := c.DefaultQuery("room", "general")
		userID := c.DefaultQuery("user", "anonimo")

		conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		cl := &client.Client{
			ID:   userID,
			Room: room,
			Hub:  h,
			Conn: conn,
			Send: make(chan client.Message, 64),
		}

		h.Register(cl)

		go cl.WritePump()
		go cl.ReadPump()
	}
}
