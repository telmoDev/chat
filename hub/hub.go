package hub

import (
	"log"
	"sync"

	"github.com/telmoDev/chat/client"
)

type Hub struct {
	rooms      map[string]map[*client.Client]bool
	broadcast  chan client.Message
	register   chan *client.Client
	unregister chan *client.Client
	mu         sync.RWMutex
}

func New() *Hub {
	return &Hub{
		rooms:      make(map[string]map[*client.Client]bool),
		broadcast:  make(chan client.Message, 256),
		register:   make(chan *client.Client),
		unregister: make(chan *client.Client),
	}
}

// Run es el loop central del Hub - corre en una sola goroutine
// toda la mutacion del estado pasa por aqui, sin locks
func (h *Hub) Run() {
	for {
		select {
		case c := <-h.register:
			h.mu.Lock()
			if _, ok := h.rooms[c.Room]; !ok {
				h.rooms[c.Room] = make(map[*client.Client]bool)
			}
			h.rooms[c.Room][c] = true
			h.mu.Unlock()
			log.Printf("%s entro a #%s", c.ID, c.Room)

			// notificar a la sala que alguien entro
			h.Broadcast(client.Message{
				Type:    "join",
				Room:    c.Room,
				Sender:  "sistema",
				Content: c.ID + "se une al chat",
			})
		case c := <-h.unregister:
			h.mu.Lock()
			if clients, ok := h.rooms[c.Room]; ok {
				if _, ok := clients[c]; ok {
					delete(clients, c)
					close(c.Send)
					if len(clients) == 0 {
						delete(h.rooms, c.Room)
					}
				}
			}
			h.mu.Unlock()
			log.Printf("%s salio de #%s", c.ID, c.Room)

			h.Broadcast(client.Message{
				Type:    "leave",
				Room:    c.Room,
				Sender:  "sistema",
				Content: c.ID + "salio del chat",
			})
		case msg := <-h.broadcast:
			h.mu.Lock()
			clients := h.rooms[msg.Room]
			h.mu.Unlock()

			for c := range clients {
				select {
				case c.Send <- msg:
				default:
					close(c.Send)
					h.mu.Lock()
					delete(h.rooms[msg.Room], c)
					h.mu.Unlock()
				}
			}
		}
	}
}

func (h *Hub) Register(c *client.Client) {
	h.register <- c
}

func (h *Hub) Unregister(c *client.Client) {
	h.unregister <- c
}

func (h *Hub) Broadcast(msg client.Message) {
	h.broadcast <- msg
}
