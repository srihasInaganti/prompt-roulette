# Prompt Roulette

A multiplayer web game in the spirit of Gartic Phone / Photo Roulette.

- **Frontend** — React + Vite + TypeScript, deployed to **Vercel**
- **Backend** — Go (chi + gorilla/websocket), deployed to **Render** (Docker)
- **Realtime** — WebSocket per room, broadcast through an in-memory hub
- **Persistence** — Postgres (optional; backend runs without `DATABASE_URL`)

## Local development

### Backend

```bash
cd backend
cp .env.example .env
go mod tidy
go run ./cmd/server
# listens on :8080
```

### Frontend

```bash
cd frontend
cp .env.example .env
npm install
npm run dev
# open http://localhost:5173
```

## Deploying

### Backend → Render

The root `render.yaml` declares a Docker web service and a free Postgres
database. From Render:

1. New → Blueprint → point at this repo
2. After deploy, set `ALLOWED_ORIGINS` to your Vercel URL
   (e.g. `https://prompt-roulette.vercel.app`)

### Frontend → Vercel

1. Import the repo, set **Root Directory** to `frontend`
2. Vercel auto-detects Vite; `vercel.json` handles SPA rewrites
3. Add env vars:
   - `VITE_API_BASE_URL=https://<your-render-service>.onrender.com`
   - `VITE_WS_BASE_URL=wss://<your-render-service>.onrender.com`

## Layout

```
backend/
  cmd/server/         entrypoint
  internal/game/      rooms, players, phases
  internal/ws/        hub + per-connection client
  internal/handlers/  HTTP + WebSocket upgrade
  internal/db/        Postgres pool (nil-safe)
frontend/
  src/pages/          Lobby, Room
  src/hooks/          useWebSocket
  src/lib/api.ts      REST client + WS_BASE
```

See `CLAUDE.md` for technical/architectural notes.
