# Deploying Tic-Tac-Toe on Oracle Cloud

This guide provides a step-by-step walkthrough to deploy your full-stack Tic-Tac-Toe game onto an Oracle Cloud Infrastructure (OCI) Virtual Machine.

### Architecture Overview
1. **Oracle Cloud VM**: Both the backend and frontend will be hosted on a single Oracle Cloud VM for simplicity and reduced cost.
2. **Backend**: Nakama server containerized with Docker, pulling your custom Go logic.
3. **Database**: Since your CockroachDB is already hosted on `cockroachlabs.cloud`, your cloud backend will connect to it exactly as it does from your local machine.
4. **Frontend**: Static Vite/React build, served using Nginx or deployed directly via a cloud provider.

---

## Step 1: Provisioning the Oracle Cloud VM

1. Log into your **Oracle Cloud Console**.
2. Navigate to **Compute > Instances** and click **Create Instance**.
3. **Image & Shape**: 
    - Choose the **Oracle Linux** image.
    - Choose an **Always Free** eligible shape if available (e.g., *VM.Standard.E2.1.Micro* or the ARM-based *VM.Standard.A1.Flex*).
4. **Networking**: Ensure you assign a **Public IP address**.
5. **SSH Keys**: Download the auto-generated SSH key pair or paste your own public key. You'll need this to connect.
6. Click **Create** and wait for the instance to transition to the *Running* state. Copy its **Public IP Address**.

## Step 2: Configure Virtual Cloud Network (VCN) Ingress Rules
By default, Oracle blocks incoming traffic. You need to open ports so players can reach your server.

1. Go to **Networking > Virtual Cloud Networks**.
2. Click your VCN, then click **Security Lists** on the left menu, and select your *Default Security List*.
3. Click **Add Ingress Rules** and add the following 3 rules (0.0.0.0/0 as Source CIDR):
   - **TCP Port 80** & **443**: For the frontend web server (HTTP/HTTPS)
   - **TCP Port 7350** & **7351**: For Nakama gameplay and API

**Note for Oracle Linux VMs**: Oracle Linux images use `firewalld` which blocks ports internally by default. To open them on the VM:
```bash
sudo firewall-cmd --zone=public --permanent --add-port=80/tcp
sudo firewall-cmd --zone=public --permanent --add-port=443/tcp
sudo firewall-cmd --zone=public --permanent --add-port=7350/tcp
sudo firewall-cmd --zone=public --permanent --add-port=7351/tcp
sudo firewall-cmd --reload
```

## Step 3: Server Setup & Installing Docker

Connect to your VM via SSH:
```bash
ssh -i /Users/vasanths/Downloads/ssh-key-2026-03-29.key opc@140.245.243.80
```

Install Docker, Docker Compose, Git, and Node.js:
```bash
sudo dnf update -y
sudo dnf install -y dnf-utils git nodejs
sudo dnf config-manager --add-repo=https://download.docker.com/linux/centos/docker-ce.repo
sudo dnf install -y docker-ce docker-ce-cli containerd.io docker-compose-plugin
sudo systemctl enable --now docker
sudo usermod -aG docker opc
newgrp docker
```

## Step 4: Preparing the Application Code
Locally, the code connects to `127.0.0.1`. We need the deployed frontend to connect to your VM's Public IP. I have already updated your `frontend/src/nakama.ts` to use Environment Variables to handle this securely!

### Copying to the Server
You can simply clone your git repository onto the VM. Or if you haven't uploaded it to Github, use `scp` from your local machine to securely copy the project folder over:
```bash
# Run this locally on your Mac
scp -i /Users/vasanths/Downloads/ssh-key-2026-03-29.key -r ~/Projects/tic-tac-toe-lila opc@140.245.243.80:~/tic-tac-toe-lila
```

## Step 5: Backend Build & Startup (On the Server)
Since Nakama relies on a compiled `.so` module from your Go code, we must compile it for the Linux VM. The best way is to use a custom `Dockerfile` so it works flawlessly every time, regardless of VM architecture.

Inside `~/tic-tac-toe-lila/backend/` on your server, create a `Dockerfile`:
```dockerfile
# backend/Dockerfile
FROM heroiclabs/nakama-pluginbuilder:3.27.0 AS builder
ENV GO111MODULE on
ENV CGO_ENABLED 1
WORKDIR /backend
COPY . .
# Compile our game logic as a Go plugin
RUN go build --trimpath --mod=vendor --buildmode=plugin -o ./modules/tic-tac-toe.so

FROM registry.heroiclabs.com/heroiclabs/nakama:3.27.0
# Copy the compiled plugin to Nakama modules directory
COPY --from=builder /backend/modules/tic-tac-toe.so /nakama/data/modules/
```

Update your `docker-compose.yml` (on the server) to use the Dockerfile instead of mapping the local volume. Swap out the `image` instruction under `nakama` for a `build` block:
```yaml
services:
  nakama:
    build: .
    # Instead of pulling an image, it builds our custom image mapped above
    ...
```

Run the backend:
```bash
cd ~/tic-tac-toe-lila/backend
docker compose up -d --build
```

## Step 6: Deploy the Frontend

Navigate to your frontend directory on the server:
```bash
cd ~/tic-tac-toe-lila/frontend
npm install
```

Create a `.env` file that points to the public IP address of your VM:
```bash
echo "VITE_NAKAMA_HOST=<YOUR_VM_PUBLIC_IP>" > .env
```

Build the static output:
```bash
npm run build
```
This process creates a `dist/` block filled with the static HTML/JS necessary for the game.

To serve it safely, you can use a basic Nginx container or Python's HTTP server:
```bash
# Simplest method to start serving web traffic temporarily
cd dist
sudo python3 -m http.server 80
```
*Note: For a fully finalized production deployment, you would route this `dist/` folder behind an Nginx container combined with a free `Let's Encrypt` SSL certificate to provide domain-based HTTPS encryption.* 

## Ready to Play!
At this point, you can navigate your browser to `http://<YOUR_VM_PUBLIC_IP>`, type a username, and play with anyone around the world!
