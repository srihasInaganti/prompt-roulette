const API_BASE = import.meta.env.VITE_API_BASE_URL ?? "http://localhost:8080";
export const WS_BASE = import.meta.env.VITE_WS_BASE_URL ?? "ws://localhost:8080";

export type CreateRoomResponse = {
  roomCode: string;
  playerId: string;
};

export type Player = {
  id: string;
  name: string;
  host: boolean;
  score: number;
};

export type Room = {
  code: string;
  createdAt: string;
  phase: string;
  players: Player[];
};

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`${API_BASE}${path}`, {
    ...init,
    headers: {
      "Content-Type": "application/json",
      ...(init?.headers ?? {}),
    },
  });
  if (!res.ok) {
    const body = await res.text();
    throw new Error(body || `${res.status} ${res.statusText}`);
  }
  return res.json() as Promise<T>;
}

export function createRoom(hostName: string) {
  return request<CreateRoomResponse>("/api/rooms", {
    method: "POST",
    body: JSON.stringify({ hostName }),
  });
}

export function getRoom(code: string) {
  return request<Room>(`/api/rooms/${encodeURIComponent(code)}`);
}
