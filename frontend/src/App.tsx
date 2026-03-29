// frontend/src/App.tsx
import { useState } from 'react';
import { authenticate } from './nakama.ts';
import Board from './Board.tsx';
import './App.css';

// This matches the MatchState struct from your Go backend
interface MatchState {
  Board: number[];
  Turn: number;
  Winner: number;
  PlayerX: string;
  PlayerO: string;
  PlayerXName: string;
  PlayerOName: string;
}

function App() {

  const [socket, setSocket] = useState<any>(null);
  const [matchId, setMatchId] = useState<string>('');
  const [gameState, setGameState] = useState<MatchState | null>(null);
  const [mySessionId, setMySessionId] = useState<string>('');
  const [playerName, setPlayerName] = useState<string>('');
  const [isJoined, setIsJoined] = useState<boolean>(false);
  const [client, setClient] = useState<any>(null);
  const [session, setSession] = useState<any>(null);
  const [leaderboard, setLeaderboard] = useState<any[]>([]);
  const [showLeaderboard, setShowLeaderboard] = useState<boolean>(false);

  const findNewMatch = async (c: any, s: any, sock: any) => {
    try {
      console.log("2. Calling RPC...");
      const rpcRes = await c.rpc(s, "join_or_create_match", {});
      const payload = typeof rpcRes.payload === 'string' ? JSON.parse(rpcRes.payload) : rpcRes.payload;
      const mId = payload.match_id; 
      setMatchId(mId);

      sock.onmatchdata = (result: any) => {
        if (result.op_code === 2) {
          const state = JSON.parse(new TextDecoder().decode(result.data));
          setGameState(state);
        }
      };

      console.log("3. Joining Match via Socket...");
      const match = await sock.joinMatch(mId);
      setMySessionId(match.self.session_id);
    } catch (e) {
      console.error("Matchmaking Error:", e);
    }
  };

  const handleJoin = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!playerName.trim()) return;

    try {
      console.log("1. Authenticating...");
      const { client: c, session: s, socket: sock } = await authenticate(playerName);
      setClient(c);
      setSession(s);
      setSocket(sock);
      setIsJoined(true);

      await findNewMatch(c, s, sock);
    } catch (e) {
      console.error("Nakama Auth Error:", e);
    }
  };

  const handlePlayAgain = async () => {
    try {
      if (socket && matchId) {
        await socket.leaveMatch(matchId);
      }
    } catch(e) { console.error("Leave match err", e); }
    
    setGameState(null);
    setMatchId('');
    setMySessionId('');
    
    // Always attempt to get a fresh connection to be safe against timeouts or backend restarts!
    try {
      const { client: c, session: s, socket: sock } = await authenticate(playerName);
      setClient(c);
      setSession(s);
      setSocket(sock);
      await findNewMatch(c, s, sock);
    } catch (e) {
      console.error("Reconnection Error:", e);
      setIsJoined(false); // Back to login if critical failure
    }
  };

  const handleMove = (index: number) => {
    if (!socket || !matchId || !gameState) return;

    // Send OpCode 1 (Move) to the backend
    socket.sendMatchState(matchId, 1, JSON.stringify({ index }));
  };

  const fetchLeaderboard = async () => {
    if (!client || !session) return;
    try {
      // Fetch top 10 players from tic-tac-toe-stats leaderboard
      const result = await client.listLeaderboardRecords(session, "tic-tac-toe-stats", [], 10);
      setLeaderboard(result.records || []);
      setShowLeaderboard(true);
    } catch (e) {
      console.error("Failed to fetch leaderboard", e);
    }
  };

  if (!isJoined) {
    return (
      <div className="login-container">
        <form onSubmit={handleJoin} className="login-form">
          <h1>Welcome to Tic-Tac-Toe</h1>
          <input 
            type="text" 
            placeholder="Enter your name" 
            value={playerName} 
            onChange={e => setPlayerName(e.target.value)} 
            required 
          />
          <button type="submit">Find Match</button>
        </form>
      </div>
    );
  }

  if (!gameState) {
    return <div className="loading">Connecting to Nakama...</div>;
  }

  const isMyTurn = gameState.Turn === (mySessionId === gameState.PlayerX ? 1 : 2);
  const mySymbol = mySessionId === gameState.PlayerX ? 'X' : 'O';
  const opponentName = mySymbol === 'X' ? gameState.PlayerOName : gameState.PlayerXName;

  return (
    <div className="game-container">
      <header>
        <h1>Tic-Tac-Toe</h1>
        <div className="status-badge">
          You: <strong>{playerName}</strong> (<span className={mySymbol}>{mySymbol}</span>)
          <br />
          vs. {opponentName ? <strong>{opponentName}</strong> : <em>Waiting for opponent...</em>}
        </div>
      </header>

      <div className={`turn-info ${isMyTurn ? 'active' : ''}`}>
        {gameState.Winner === 0 ? (
          isMyTurn ? "Your Turn!" : "Opponent's Turn..."
        ) : (
          <div className="winner-announcement">
            {gameState.Winner === 4 ? "Opponent Disconnected!" :
             gameState.Winner === 3 ? "It's a Draw!" : 
             `${gameState.Winner === 1 ? gameState.PlayerXName : gameState.PlayerOName} won the match!`}
            <br/>
            <button className="play-again-btn" onClick={handlePlayAgain}>Play Again</button>
          </div>
        )}
      </div>

      <Board 
        board={gameState.Board} 
        onMove={handleMove} 
        disabled={!isMyTurn || gameState.Winner !== 0} 
      />
      
      <div className="match-controls">
        <div className="match-id">Match: {matchId}</div>
        <button className="leaderboard-btn" onClick={fetchLeaderboard}>🏆 View Leaderboard</button>
      </div>

      {showLeaderboard && (
        <div className="leaderboard-modal">
          <div className="leaderboard-content">
            <h2>🌍 Top Players</h2>
            {leaderboard.length === 0 ? (
              <p>No wins recorded yet!</p>
            ) : (
              <ul>
                {leaderboard.map((record: any, idx: number) => {
                  let losses = 0;
                  let streak = 0;
                  if (record.metadata) {
                    try {
                      const meta = typeof record.metadata === 'string' ? JSON.parse(record.metadata) : record.metadata;
                      losses = meta.losses || 0;
                      streak = meta.current_streak || 0;
                    } catch (e) {}
                  }
                  
                  return (
                    <li key={record.owner_id} className={record.owner_id === mySessionId ? 'my-rank' : ''}>
                      <span className="rank">#{idx + 1}</span>
                      <span className="name">{record.username} <span style={{fontSize: "0.7em", opacity: 0.8}}>🔥{streak}</span></span>
                      <span className="score">{record.score}W - {losses}L</span>
                    </li>
                  )
                })}
              </ul>
            )}
            <button className="close-btn" onClick={() => setShowLeaderboard(false)}>Close</button>
          </div>
        </div>
      )}
    </div>
  );
}

export default App;
