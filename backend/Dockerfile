# Stage 1: Compile the Go plugin using the official Nakama plugin builder
FROM heroiclabs/nakama-pluginbuilder:3.27.0 AS builder

ENV GO111MODULE=on
ENV CGO_ENABLED=1

WORKDIR /backend

# Copy go module files first for layer caching
COPY go.mod go.sum ./
RUN go mod download

# Copy source code and compile the plugin
COPY . .
RUN go build --trimpath --mod=mod --buildmode=plugin -o ./modules/tic-tac-toe.so

# Stage 2: Run Nakama with the compiled plugin
FROM registry.heroiclabs.com/heroiclabs/nakama:3.27.0

# Copy compiled plugin into Nakama's modules directory
COPY --from=builder /backend/modules/tic-tac-toe.so /nakama/data/modules/
