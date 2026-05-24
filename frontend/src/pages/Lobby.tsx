import { useState } from "react";
import { useNavigate } from "react-router-dom";
import { createRoom } from "../lib/api";

export default function Lobby() {
  const navigate = useNavigate();
  const [name, setName] = useState("");
  const [code, setCode] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function handleCreate() {
    if (!name.trim()) return;
    setBusy(true);
    setError(null);
    try {
      const { roomCode, playerId } = await createRoom(name.trim());
      sessionStorage.setItem(`pr:${roomCode}:playerId`, playerId);
      sessionStorage.setItem(`pr:${roomCode}:name`, name.trim());
      navigate(`/room/${roomCode}`);
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    } finally {
      setBusy(false);
    }
  }

  function handleJoin() {
    if (!name.trim() || !code.trim()) return;
    const upper = code.trim().toUpperCase();
    sessionStorage.setItem(`pr:${upper}:name`, name.trim());
    navigate(`/room/${upper}`);
  }

  return (
    <div className="col">
      <h1>Prompt Roulette</h1>
      <p style={{ opacity: 0.7 }}>
        A multiplayer drawing-and-guessing game. Create a room or join one with a code.
      </p>

      <div className="card col">
        <label className="col">
          <span>Your name</span>
          <input value={name} onChange={(e) => setName(e.target.value)} placeholder="Player one" />
        </label>
        <button onClick={handleCreate} disabled={busy || !name.trim()}>
          {busy ? "Creating..." : "Create new room"}
        </button>
      </div>

      <div className="card col">
        <label className="col">
          <span>Join with code</span>
          <input
            value={code}
            onChange={(e) => setCode(e.target.value.toUpperCase())}
            placeholder="ABCD"
            maxLength={6}
          />
        </label>
        <button onClick={handleJoin} disabled={!name.trim() || !code.trim()}>
          Join room
        </button>
      </div>

      {error && <p style={{ color: "#ff6b6b" }}>{error}</p>}
    </div>
  );
}
