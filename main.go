package main

import (
	"github.com/gin-gonic/gin"
	"github.com/telmoDev/chat/handlers"
	"github.com/telmoDev/chat/hub"
)

func main() {
	h := hub.New()
	go h.Run()

	r := gin.Default()
	r.GET("/ws", handlers.WsHandler(h))
	// r.Static("/", "./static")
	r.GET("/", func(c *gin.Context) {
		c.File("./static/index.html")
	})

	r.Run(":8080")
}
