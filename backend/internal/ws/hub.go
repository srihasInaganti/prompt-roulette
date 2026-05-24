package ws

import (
	"encoding/json"
	"log"
	"sync"

	"github.com/srihasinaganti/prompt-roulette/backend/internal/game"
)

type Envelope struct {
	Type    string          `json:"type"`
	RoomCode string         `json:"roomCode,omitempty"`
	From    string          `json:"from,omitempty"`
	Payload json.RawMessage `json:"payload,omitempty"`
}

type Hub struct {
	mu       sync.RWMutex
	rooms    map[string]map[*Client]struct{}
	register chan *Client
	leave    chan *Client
	inbound  chan inbound
	manager  *game.Manager
}

type inbound struct {
	client *Client
	msg    Envelope
}

func NewHub(m *game.Manager) *Hub {
	return &Hub{
		rooms:    make(map[string]map[*Client]struct{}),
		register: make(chan *Client, 32),
		leave:    make(chan *Client, 32),
		inbound:  make(chan inbound, 256),
		manager:  m,
	}
}

func (h *Hub) Run() {
	for {
		select {
		case c := <-h.register:
			h.mu.Lock()
			set, ok := h.rooms[c.RoomCode]
			if !ok {
				set = make(map[*Client]struct{})
				h.rooms[c.RoomCode] = set
			}
			set[c] = struct{}{}
			h.mu.Unlock()
			h.Broadcast(c.RoomCode, Envelope{Type: "player_joined", From: c.PlayerID})

		case c := <-h.leave:
			h.mu.Lock()
			if set, ok := h.rooms[c.RoomCode]; ok {
				if _, ok := set[c]; ok {
					delete(set, c)
					close(c.send)
				}
				if len(set) == 0 {
					delete(h.rooms, c.RoomCode)
				}
			}
			h.mu.Unlock()
			h.manager.RemovePlayer(c.RoomCode, c.PlayerID)
			h.Broadcast(c.RoomCode, Envelope{Type: "player_left", From: c.PlayerID})

		case in := <-h.inbound:
			h.handle(in)
		}
	}
}

func (h *Hub) Register(c *Client) { h.register <- c }
func (h *Hub) Leave(c *Client)    { h.leave <- c }

func (h *Hub) Broadcast(roomCode string, env Envelope) {
	env.RoomCode = roomCode
	data, err := json.Marshal(env)
	if err != nil {
		log.Printf("ws: marshal: %v", err)
		return
	}
	h.mu.RLock()
	defer h.mu.RUnlock()
	for c := range h.rooms[roomCode] {
		select {
		case c.send <- data:
		default:
			// drop slow client
		}
	}
}

func (h *Hub) handle(in inbound) {
	switch in.msg.Type {
	case "ping":
		in.client.send <- mustMarshal(Envelope{Type: "pong"})
	case "chat", "submit_prompt", "submit_drawing", "submit_guess":
		// Echo to room. Real game logic goes in internal/game and gets dispatched here.
		h.Broadcast(in.client.RoomCode, in.msg)
	default:
		log.Printf("ws: unknown message type %q", in.msg.Type)
	}
}

func mustMarshal(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}
