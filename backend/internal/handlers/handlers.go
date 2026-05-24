package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/srihasinaganti/prompt-roulette/backend/internal/game"
	"github.com/srihasinaganti/prompt-roulette/backend/internal/ws"
)

type Handlers struct {
	manager *game.Manager
	hub     *ws.Hub
}

func New(m *game.Manager, h *ws.Hub) *Handlers {
	return &Handlers{manager: m, hub: h}
}

func (h *Handlers) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

type createRoomReq struct {
	HostName string `json:"hostName"`
}

type createRoomResp struct {
	RoomCode string `json:"roomCode"`
	PlayerID string `json:"playerId"`
}

func (h *Handlers) CreateRoom(w http.ResponseWriter, r *http.Request) {
	var req createRoomReq
	_ = json.NewDecoder(r.Body).Decode(&req)
	if strings.TrimSpace(req.HostName) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "hostName required"})
		return
	}

	room, err := h.manager.CreateRoom()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	playerID := randomID()
	if err := h.manager.JoinRoom(room.Code, &game.Player{ID: playerID, Name: req.HostName}); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, createRoomResp{RoomCode: room.Code, PlayerID: playerID})
}

func (h *Handlers) GetRoom(w http.ResponseWriter, r *http.Request) {
	code := strings.ToUpper(chi.URLParam(r, "code"))
	room, ok := h.manager.GetRoom(code)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "room not found"})
		return
	}
	writeJSON(w, http.StatusOK, room)
}

func (h *Handlers) WebSocket(w http.ResponseWriter, r *http.Request) {
	code := strings.ToUpper(r.URL.Query().Get("room"))
	name := strings.TrimSpace(r.URL.Query().Get("name"))
	playerID := r.URL.Query().Get("playerId")

	if code == "" || name == "" {
		http.Error(w, "room and name query params required", http.StatusBadRequest)
		return
	}
	if _, ok := h.manager.GetRoom(code); !ok {
		http.Error(w, "room not found", http.StatusNotFound)
		return
	}
	if playerID == "" {
		playerID = randomID()
		if err := h.manager.JoinRoom(code, &game.Player{ID: playerID, Name: name}); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}
	if err := ws.Serve(h.hub, w, r, code, playerID); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func randomID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
