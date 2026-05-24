import { useEffect, useState } from "react";
import { useNavigate, useParams } from "react-router-dom";
import { useWebSocket, WSMessage } from "../hooks/useWebSocket";
import { getRoom, Room as RoomState } from "../lib/api";

export default function Room() {
  const { code = "" } = useParams();
  const navigate = useNavigate();

  const name = sessionStorage.getItem(`pr:${code}:name`) ?? "";
  const playerId = sessionStorage.getItem(`pr:${code}:playerId`) ?? undefined;

  const [room, setRoom] = useState<RoomState | null>(null);
  const [log, setLog] = useState<WSMessage[]>([]);
  const [chat, setChat] = useState("");

  useEffect(() => {
    if (!name) {
      navigate("/");
      return;
    }
    getRoom(code).then(setRoom).catch(() => navigate("/"));
  }, [code, name, navigate]);

  const { status, send } = useWebSocket({
    roomCode: code,
    name,
    playerId,
    onMessage: (msg) => {
      setLog((prev) => [...prev.slice(-49), msg]);
      if (msg.type === "player_joined" || msg.type === "player_left") {
        getRoom(code).then(setRoom).catch(() => {});
      }
    },
  });

  function sendChat() {
    if (!chat.trim()) return;
    send({ type: "chat", payload: { text: chat.trim() } });
    setChat("");
  }

  if (!name) return null;

  return (
    <div className="col">
      <div className="row" style={{ justifyContent: "space-between" }}>
        <h2>Room {code}</h2>
        <span style={{ opacity: 0.7 }}>ws: {status}</span>
      </div>

      <div className="card col">
        <strong>Players</strong>
        <ul>
          {room?.players.map((p) => (
            <li key={p.id}>
              {p.name} {p.host && <em>(host)</em>}
            </li>
          ))}
        </ul>
      </div>

      <div className="card col">
        <strong>Chat / events</strong>
        <div
          style={{
            maxHeight: 240,
            overflowY: "auto",
            fontFamily: "ui-monospace, monospace",
            fontSize: 12,
          }}
        >
          {log.map((m, i) => (
            <div key={i}>
              [{m.type}] {m.from ? `${m.from}: ` : ""}
              {typeof m.payload === "object" ? JSON.stringify(m.payload) : String(m.payload ?? "")}
            </div>
          ))}
        </div>
        <div className="row">
          <input
            value={chat}
            onChange={(e) => setChat(e.target.value)}
            onKeyDown={(e) => e.key === "Enter" && sendChat()}
            placeholder="say something..."
            style={{ flex: 1 }}
          />
          <button onClick={sendChat} disabled={status !== "open"}>
            Send
          </button>
        </div>
      </div>
    </div>
  );
}
