# 🎮 Tic-Tac-Toe — Multiplayer Online Game

A real-time, server-authoritative multiplayer Tic-Tac-Toe game built with a React/Vite frontend, a Go backend running on [Nakama](https://heroiclabs.com/nakama/), and CockroachDB for persistent storage. Deployed on Oracle Cloud Infrastructure (OCI) with Nginx and HTTPS via Let's Encrypt.

---

## 📐 Architecture

```
Browser (React/Vite)
       │  HTTPS / WSS
       ▼
  Nginx (vasanth.sbs)
  ├── /          → Static frontend files (/var/www/tic-tac-toe)
  ├── /v2/*      → Proxy → Nakama HTTP API (localhost:7350)
  └── /ws        → Proxy → Nakama WebSocket (localhost:7350)
       │
       ▼
  Nakama Server (Docker)
  ├── Go Plugin  → match_*.go (game logic compiled as .so)
  └── Database   → CockroachDB (CockroachDB Cloud)
```

---

## 🛠️ Tech Stack

| Layer      | Technology                                      |
|------------|-------------------------------------------------|
| Frontend   | React 18, Vite, TypeScript, Vanilla CSS         |
| Backend    | [Nakama 3.27.0](https://heroiclabs.com/) + Go 1.24 |
| Database   | CockroachDB (hosted on CockroachDB Cloud)       |
| Realtime   | Nakama WebSockets (WSS in production)           |
| Hosting    | Oracle Cloud VM (Oracle Linux)                  |
| Web Server | Nginx + Certbot (Let's Encrypt SSL)             |
| CI/CD      | Manual deploy via SSH + SCP                     |

---

## 📁 Project Structure

```
tic-tac-toe-lila/
├── backend/
│   ├── Dockerfile              # Multi-stage build: compile Go plugin → Nakama image
│   ├── docker-compose.yml      # Nakama + Prometheus services
│   ├── .env.example            # Template — copy to .env with real DB credentials
│   ├── go.mod / go.sum
│   ├── main.go                 # Nakama module entry point, RPC & match handler registration
│   ├── match_init.go           # Match initialisation (board state, metadata)
│   ├── match_join_attempt.go   # Validates join requests (max 2 players)
│   ├── match_join.go           # Assigns X/O, broadcasts updated state
│   ├── match_loop.go           # Game tick: processes moves, checks win/draw
│   ├── match_leave.go          # Handles disconnects, awards forfeit wins
│   ├── match_logic.go          # Pure game logic: win detection, board validation
│   ├── match_signal.go         # Signal handling
│   ├── match_terminate.go      # Cleanup on match end
│   ├── match_broadcast.go      # Helpers to broadcast state to all players
│   └── match_rpc.go            # RPC: join_or_create_match, leaderboard updates
└── frontend/
    ├── src/
    │   ├── App.tsx             # Main game UI, state management, WebSocket handling
    │   ├── App.css             # All styles (responsive, mobile-first)
    │   ├── Board.tsx           # Board grid component
    │   ├── nakama.ts           # Nakama JS client setup, authentication, socket
    │   └── main.tsx            # React entry point
    ├── index.html
    ├── vite.config.ts
    └── package.json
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

This builds the Go plugin via Docker and starts Nakama:

```bash
cd backend
docker compose up --build
```

> First build takes ~2–3 minutes (compiles the Go plugin). Subsequent builds are cached.

Nakama will be available at `http://localhost:7350`.  
Nakama console at `http://localhost:7351`.

### 4. Start the frontend

```bash
cd frontend
npm install
npm run dev
```

Open `http://localhost:5173` in your browser.

> The frontend auto-detects `http://` vs `https://` and switches between `ws://` and `wss://` automatically — no env vars needed locally.

---

## 🌐 Production Deployment (Oracle Cloud)

### Server Requirements
- Oracle Cloud VM (Oracle Linux 8+)
- Ports open: `80`, `443`, `7350`, `7351`
- Docker + Docker Compose installed
- Nginx + Certbot (Let's Encrypt)

### 1. Provision the VM

Follow Oracle Cloud console to create an instance with a public IP. Then open firewall ports:

```bash
sudo firewall-cmd --zone=public --permanent --add-port=80/tcp
sudo firewall-cmd --zone=public --permanent --add-port=443/tcp
sudo firewall-cmd --zone=public --permanent --add-port=7350/tcp
sudo firewall-cmd --zone=public --permanent --add-port=7351/tcp
sudo firewall-cmd --reload
```

Also allow Nginx to proxy to Nakama (SELinux):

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

Install and configure Nginx to serve the frontend and proxy Nakama:

```bash
sudo dnf install -y nginx
sudo systemctl enable --now nginx
```

Create `/etc/nginx/conf.d/tic-tac-toe.conf`:

```nginx
server {
    server_name vasanth.sbs;

    # Serve frontend static files
    root /var/www/tic-tac-toe;
    index index.html;
    location / {
        try_files $uri $uri/ /index.html;
    }

    # Proxy Nakama REST API
    location /v2 {
        proxy_pass http://127.0.0.1:7350;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }

    # Proxy Nakama WebSocket (must use wss:// from HTTPS pages)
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

Build locally and upload:

```bash
# Locally
cd frontend
npm run build
scp -i ~/Downloads/ssh-key.key -r dist/* opc@<SERVER_IP>:/var/www/tic-tac-toe/
```

Or build on the server:

```bash
cd ~/tic-tac-toe-lila/frontend
npm install
npm run build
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

After a full DB reset, restart Nakama so it re-runs migrations:
```bash
docker restart backend-nakama-1
```

---

## 🎯 Game Features

- **Real-time multiplayer** via Nakama WebSockets
- **Server-authoritative** — all move validation happens on the server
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
| `ws:// blocked on HTTPS` | Socket not using SSL | Already fixed via `createSocket(NAKAMA_SECURE)` |
| `Permission denied` (Nginx → Nakama) | SELinux blocking proxy | `sudo setsebool -P httpd_can_network_connect 1` |
| Container exits with code 2 | Bad config flag / DB unreachable | `docker logs backend-nakama-1 2>&1 \| head -30` |
| `stat() Permission denied` | Wrong file ownership | `sudo chown -R nginx:nginx /var/www/tic-tac-toe` |