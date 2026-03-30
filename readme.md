# 🎮 Tic-Tac-Toe — Multiplayer Online Game

A real-time, server-authoritative multiplayer Tic-Tac-Toe game built with a React/Vite frontend, a Go backend running on [Nakama](https://heroiclabs.com/nakama/), and CockroachDB for persistent storage. Deployed on Oracle Cloud Infrastructure (OCI) with Nginx and HTTPS via Let's Encrypt.

Live at: **https://vasanth.sbs**

---

## 📐 Architecture

```
Browser (React/Vite)
       |  HTTPS / WSS
       v
  Nginx (vasanth.sbs)
  |-- /          -> Static frontend files (/var/www/tic-tac-toe)
  |-- /v2/*      -> Proxy -> Nakama HTTP API (localhost:7350)
  +-- /ws        -> Proxy -> Nakama WebSocket (localhost:7350)
       |
       v
  Nakama Server (Docker)
  |-- Go Plugin  -> match_*.go (game logic compiled as .so)
  +-- Database   -> CockroachDB (CockroachDB Cloud)
```

---

## 🛠️ Tech Stack

| Layer      | Technology                                       |
|------------|--------------------------------------------------|
| Frontend   | React 18, Vite, TypeScript, Vanilla CSS          |
| Backend    | Nakama 3.27.0 + Go 1.24 (plugin architecture)   |
| Database   | CockroachDB (hosted on CockroachDB Cloud)        |
| Realtime   | Nakama WebSockets (auto WSS on HTTPS pages)      |
| Hosting    | Oracle Cloud VM (Oracle Linux)                   |
| Web Server | Nginx + Certbot (Let's Encrypt SSL)              |
| CI/CD      | Manual deploy via SSH + SCP                      |

---

## 🧠 Design Decisions

### Why server-authoritative?
All game logic (move validation, win detection, turn management) runs on the **Nakama server**, not the browser. This prevents cheating — a client can never send an invalid move or claim a win. The frontend only renders state broadcast from the server.

### Why Nakama?
Nakama provides full multiplayer infrastructure out of the box: device authentication (no sign-up friction), match lifecycle management, real-time WebSocket sessions, a built-in leaderboard API, and a Go plugin system for custom game logic compiled as a `.so`.

### Why CockroachDB?
PostgreSQL-compatible and fully managed with a free tier — Nakama connects to it without any custom drivers. Distributed by design with no single point of failure for player data.

### Why Nginx as a reverse proxy?
Nginx terminates TLS (HTTPS/WSS) via Let's Encrypt so Nakama doesn't need SSL certs directly. It serves the static frontend at `/` and proxies `/v2/*` (REST API) and `/ws` (WebSocket) to Nakama on `localhost:7350`. On Oracle Linux, SELinux required `httpd_can_network_connect` to permit this proxying.

### Why a multi-stage Dockerfile?
The Go plugin must be compiled with the **exact same Go version and CGO settings** as the Nakama runtime it runs in. Using `heroiclabs/nakama-pluginbuilder` as the build stage guarantees compatibility. Only the compiled `.so` is copied into the slim final image.

---

## 📡 API & Server Configuration

### Nakama WebSocket OpCodes

| OpCode | Direction        | Description |
|--------|-----------------|-------------|
| `1`    | Client -> Server | Player move — payload: `{"index": 0-8}` |
| `2`    | Server -> Client | Full game state broadcast (JSON `MatchState`) |

### MatchState schema (broadcast on every state change)

```json
{
  "Board":       [0, 0, 0, 0, 0, 0, 0, 0, 0],
  "Turn":        1,
  "Winner":      0,
  "PlayerX":     "<session_id>",
  "PlayerO":     "<session_id>",
  "PlayerXName": "alice",
  "PlayerOName": "bob"
}
```

| Field | Values | Description |
|-------|--------|-------------|
| `Board` | 9-element array | `0` = empty, `1` = X, `2` = O |
| `Turn` | `1` or `2` | Whose turn it is (X=1, O=2) |
| `Winner` | `0`-`4` | `0`=in progress, `1`=X won, `2`=O won, `3`=draw, `4`=opponent disconnected |

### RPC Endpoints

| RPC ID | Description |
|--------|-------------|
| `join_or_create_match` | Finds an open match or creates a new one. Returns `{"match_id": "..."}` |

### Nakama server flags

| Flag | Value | Description |
|------|-------|-------------|
| `--session.token_expiry_sec` | `7200` | JWT session tokens expire after 2 hours |
| `--metrics.prometheus_port` | `9100` | Prometheus metrics scrape port |
| `--logger.level` | `DEBUG` | Log verbosity (use `INFO` in production) |

### Accessing the Nakama Console
- **Local**: `http://localhost:7351` (default credentials: `admin` / `password`)
- **Server**: SSH tunnel first, then open `http://localhost:7351`:

```bash
ssh -L 7351:localhost:7351 -i ~/Downloads/ssh-key.key opc@<SERVER_IP>
```

---

## 🧪 Testing Multiplayer

### Method 1 — Two browser tabs (quickest)

1. Start backend: `cd backend && docker compose up --build`
2. Start frontend: `cd frontend && npm run dev`
3. Open `http://localhost:5173` in **Tab 1** — enter a username, click **Find Match**
4. Open `http://localhost:5173` in **Tab 2** (or incognito) — enter a different username, click **Find Match**
5. Both tabs connect to the same match — take turns clicking cells
6. Verify win/draw detection triggers correctly and the leaderboard updates

### Method 2 — Two devices on the same network

1. Find your local IP: `ipconfig getifaddr en0` (Mac)
2. Start backend and frontend as above
3. Open `http://<YOUR_LOCAL_IP>:5173` on a second device (phone/tablet)
4. Both devices share the same Nakama instance and can play together

### Method 3 — Production site

Open **https://vasanth.sbs** in two different browsers or devices with different usernames. Auto-matchmaking pairs them automatically.

### Verifying via Nakama Console

1. Open the Nakama console (see above)
2. **Matches** tab — see active matches and their state
3. **Leaderboards** -> `tic-tac-toe-wins` — verify scores update after a game ends
4. **Accounts** tab — inspect player sessions and device IDs

---

## 📁 Project Structure

```
tic-tac-toe-lila/
|-- backend/
|   |-- Dockerfile              # Multi-stage: compile Go plugin -> Nakama image
|   |-- docker-compose.yml      # Nakama + Prometheus services
|   |-- .env.example            # Template — copy to .env with real credentials
|   |-- go.mod / go.sum
|   |-- main.go                 # Module entry point, RPC & match handler registration
|   |-- match_init.go           # Match initialisation (board state, metadata)
|   |-- match_join_attempt.go   # Validates join requests (max 2 players)
|   |-- match_join.go           # Assigns X/O, broadcasts updated state
|   |-- match_loop.go           # Game tick: processes moves, checks win/draw
|   |-- match_leave.go          # Handles disconnects, awards forfeit wins
|   |-- match_logic.go          # Pure game logic: win detection, board validation
|   |-- match_signal.go         # Signal handling
|   |-- match_terminate.go      # Cleanup on match end
|   |-- match_broadcast.go      # Helpers to broadcast state to all players
|   +-- match_rpc.go            # RPC: join_or_create_match, leaderboard updates
+-- frontend/
    |-- src/
    |   |-- App.tsx             # Main game UI, state management, WebSocket handling
    |   |-- App.css             # All styles (responsive, mobile-first)
    |   |-- Board.tsx           # Board grid component
    |   |-- nakama.ts           # Nakama JS client: auth, socket, auto SSL detection
    |   +-- main.tsx            # React entry point
    |-- index.html
    |-- vite.config.ts
    +-- package.json
```

---

## 🚀 Local Development

### Prerequisites
- [Docker](https://www.docker.com/) & Docker Compose
- [Node.js](https://nodejs.org/) 18+
- A CockroachDB database (free tier at [cockroachlabs.com](https://cockroachlabs.com))

### 1. Clone the repository

```bash
git clone <your-repo-url>
cd tic-tac-toe-lila
```

### 2. Configure the backend

```bash
cd backend
cp .env.example .env
```

Edit `.env` and fill in your CockroachDB connection string:

```env
DATABASE_URL=postgresql://<user>:<password>@<host>:26257/defaultdb?sslmode=verify-full
```

### 3. Start the backend

```bash
cd backend
docker compose up --build
```

> First build takes ~2-3 minutes (compiles the Go plugin). Subsequent builds use Docker layer cache.

- Nakama API: `http://localhost:7350`
- Nakama Console: `http://localhost:7351`

### 4. Start the frontend

```bash
cd frontend
npm install
npm run dev
```

Open `http://localhost:5173`.

> The frontend auto-detects `http://` vs `https://` and switches between `ws://` and `wss://` — no env config needed locally.

---

## 🌐 Production Deployment (Oracle Cloud)

### Server Requirements
- Oracle Cloud VM (Oracle Linux 8+)
- Ports open: `80`, `443`, `7350`, `7351`
- Docker + Docker Compose installed
- Nginx + Certbot (Let's Encrypt)

### 1. Provision the VM

Create an OCI instance with a public IP. Then open firewall ports on the VM:

```bash
sudo firewall-cmd --zone=public --permanent --add-port=80/tcp
sudo firewall-cmd --zone=public --permanent --add-port=443/tcp
sudo firewall-cmd --zone=public --permanent --add-port=7350/tcp
sudo firewall-cmd --zone=public --permanent --add-port=7351/tcp
sudo firewall-cmd --reload
```

Allow Nginx to proxy to Nakama (required by SELinux on Oracle Linux):

```bash
sudo setsebool -P httpd_can_network_connect 1
```

### 2. Install dependencies on the server

```bash
sudo dnf update -y
sudo dnf install -y dnf-utils git nodejs postgresql
sudo dnf config-manager --add-repo=https://download.docker.com/linux/centos/docker-ce.repo
sudo dnf install -y docker-ce docker-ce-cli containerd.io docker-compose-plugin
sudo systemctl enable --now docker
sudo usermod -aG docker opc
newgrp docker
```

### 3. Copy project to server

```bash
# Run locally
scp -i ~/Downloads/ssh-key.key -r ~/Projects/tic-tac-toe-lila opc@<SERVER_IP>:~/tic-tac-toe-lila
```

### 4. Start the backend on the server

```bash
ssh -i ~/Downloads/ssh-key.key opc@<SERVER_IP>
cd ~/tic-tac-toe-lila/backend
cp .env.example .env
# Edit .env with your DATABASE_URL
docker compose up -d --build
```

### 5. Set up Nginx

```bash
sudo dnf install -y nginx
sudo systemctl enable --now nginx
```

Create `/etc/nginx/conf.d/tic-tac-toe.conf`:

```nginx
server {
    server_name vasanth.sbs;

    root /var/www/tic-tac-toe;
    index index.html;

    location / {
        try_files $uri $uri/ /index.html;
    }

    location /v2 {
        proxy_pass http://127.0.0.1:7350;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }

    location /ws {
        proxy_pass http://127.0.0.1:7350;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "Upgrade";
        proxy_set_header Host $host;
    }
}
```

### 6. Enable HTTPS with Certbot

```bash
sudo dnf install -y certbot python3-certbot-nginx
sudo certbot --nginx -d vasanth.sbs
```

### 7. Deploy the frontend

```bash
# Locally — build and upload
cd frontend
npm run build
scp -i ~/Downloads/ssh-key.key -r dist/* opc@<SERVER_IP>:/var/www/tic-tac-toe/
```

Or build directly on the server:

```bash
cd ~/tic-tac-toe-lila/frontend
npm install && npm run build
sudo cp -r dist/* /var/www/tic-tac-toe/
sudo chmod -R 755 /var/www/tic-tac-toe/
```

---

## 🔄 Redeploying After Code Changes

### Backend changes (Go files)

```bash
# On the server
cd ~/tic-tac-toe-lila/backend
docker compose down
docker compose up -d --build
```

### Frontend changes

```bash
# Locally
cd frontend
npm run build
scp -i ~/Downloads/ssh-key.key -r dist/* opc@<SERVER_IP>:/var/www/tic-tac-toe/
```

---

## 🗄️ Database Management

Connect to CockroachDB from the server:

```bash
PGPASSWORD=<password> psql "postgresql://<user>@<host>:26257/defaultdb?sslmode=verify-full"
```

**Reset leaderboard only:**
```sql
TRUNCATE leaderboard_record;
```

**Full data reset (wipes all users and stats):**
```sql
TRUNCATE users CASCADE;
```

After a full DB reset, restart Nakama to re-run migrations:
```bash
docker restart backend-nakama-1
```

---

## 🎯 Game Features

- **Real-time multiplayer** via Nakama WebSockets
- **Server-authoritative** — all move validation on the server
- **Auto-matchmaking** — `join_or_create_match` RPC finds or creates a game
- **Win/draw/disconnect detection** with automatic result handling
- **Leaderboard** — persistent win/loss/streak stats via CockroachDB
- **Play Again** — seamless rematch flow without re-authenticating
- **Mobile responsive** — works on phones and desktops

---

## 🐛 Troubleshooting

| Error | Cause | Fix |
|-------|-------|-----|
| `502 Bad Gateway` | Nakama container crashed | `docker restart backend-nakama-1` |
| `ws:// blocked on HTTPS` | Socket not using SSL | Fixed via `createSocket(NAKAMA_SECURE)` in `nakama.ts` |
| `connect() Permission denied` (Nginx) | SELinux blocking proxy | `sudo setsebool -P httpd_can_network_connect 1` |
| Container exits with code 2 | Bad config or DB unreachable | `docker logs backend-nakama-1 2>&1 \| head -30` |
| `stat() Permission denied` | Wrong file ownership | `sudo chown -R nginx:nginx /var/www/tic-tac-toe` |