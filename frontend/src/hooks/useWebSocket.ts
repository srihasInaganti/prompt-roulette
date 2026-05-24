import { useEffect, useRef, useState, useCallback } from "react";
import { WS_BASE } from "../lib/api";

export type WSMessage = {
  type: string;
  roomCode?: string;
  from?: string;
  payload?: unknown;
};

export type WSStatus = "connecting" | "open" | "closed";

type Options = {
  roomCode: string;
  name: string;
  playerId?: string;
  onMessage?: (msg: WSMessage) => void;
};

export function useWebSocket({ roomCode, name, playerId, onMessage }: Options) {
  const [status, setStatus] = useState<WSStatus>("connecting");
  const wsRef = useRef<WebSocket | null>(null);
  const onMessageRef = useRef(onMessage);
  onMessageRef.current = onMessage;

  useEffect(() => {
    const url = new URL(`${WS_BASE}/ws`);
    url.searchParams.set("room", roomCode);
    url.searchParams.set("name", name);
    if (playerId) url.searchParams.set("playerId", playerId);

    const ws = new WebSocket(url.toString());
    wsRef.current = ws;
    setStatus("connecting");

    ws.onopen = () => setStatus("open");
    ws.onclose = () => setStatus("closed");
    ws.onerror = () => setStatus("closed");
    ws.onmessage = (ev) => {
      try {
        const msg = JSON.parse(ev.data) as WSMessage;
        onMessageRef.current?.(msg);
      } catch {
        // ignore non-JSON
      }
    };

    return () => {
      ws.close();
      wsRef.current = null;
    };
  }, [roomCode, name, playerId]);

  const send = useCallback((msg: WSMessage) => {
    const ws = wsRef.current;
    if (ws && ws.readyState === WebSocket.OPEN) {
      ws.send(JSON.stringify(msg));
    }
  }, []);

  return { status, send };
}
