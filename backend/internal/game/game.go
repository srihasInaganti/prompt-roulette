package game

import (
	"crypto/rand"
	"errors"
	"math/big"
	"sync"
	"time"

	"github.com/srihasinaganti/prompt-roulette/backend/internal/db"
)

type Phase string

const (
	PhaseLobby   Phase = "lobby"
	PhasePrompt  Phase = "prompt"
	PhaseDraw    Phase = "draw"
	PhaseGuess   Phase = "guess"
	PhaseReveal  Phase = "reveal"
	PhaseEnded   Phase = "ended"
)

type Player struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Host  bool   `json:"host"`
	Score int    `json:"score"`
}

type Round struct {
	Index    int               `json:"index"`
	Phase    Phase             `json:"phase"`
	DeadlineUnix int64         `json:"deadlineUnix"`
	Submissions map[string]any `json:"submissions"`
}

type Room struct {
	mu sync.RWMutex

	Code      string    `json:"code"`
	CreatedAt time.Time `json:"createdAt"`
	Phase     Phase     `json:"phase"`
	Players   []*Player `json:"players"`
	Round     *Round    `json:"round,omitempty"`
}

type Manager struct {
	mu    sync.RWMutex
	rooms map[string]*Room
	store *db.Store
}

func NewManager(store *db.Store) *Manager {
	return &Manager{
		rooms: make(map[string]*Room),
		store: store,
	}
}

func (m *Manager) CreateRoom() (*Room, error) {
	code, err := randomCode(4)
	if err != nil {
		return nil, err
	}
	room := &Room{
		Code:      code,
		CreatedAt: time.Now().UTC(),
		Phase:     PhaseLobby,
		Players:   []*Player{},
	}
	m.mu.Lock()
	m.rooms[code] = room
	m.mu.Unlock()
	return room, nil
}

func (m *Manager) GetRoom(code string) (*Room, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	r, ok := m.rooms[code]
	return r, ok
}

var ErrRoomNotFound = errors.New("room not found")

func (m *Manager) JoinRoom(code string, p *Player) error {
	m.mu.RLock()
	r, ok := m.rooms[code]
	m.mu.RUnlock()
	if !ok {
		return ErrRoomNotFound
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.Players) == 0 {
		p.Host = true
	}
	r.Players = append(r.Players, p)
	return nil
}

func (m *Manager) RemovePlayer(code, playerID string) {
	m.mu.RLock()
	r, ok := m.rooms[code]
	m.mu.RUnlock()
	if !ok {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	out := r.Players[:0]
	for _, pl := range r.Players {
		if pl.ID != playerID {
			out = append(out, pl)
		}
	}
	r.Players = out
}

const codeAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

func randomCode(n int) (string, error) {
	out := make([]byte, n)
	for i := 0; i < n; i++ {
		idx, err := rand.Int(rand.Reader, big.NewInt(int64(len(codeAlphabet))))
		if err != nil {
			return "", err
		}
		out[i] = codeAlphabet[idx.Int64()]
	}
	return string(out), nil
}
