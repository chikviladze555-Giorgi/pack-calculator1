# Order Packs Calculator

**Live demo**: https://pack-calculator1.onrender.com/

A Go HTTP API with a React frontend that calculates the optimal number of shipping packs for customer orders.

## Problem

Given configurable pack sizes (default: 250, 500, 1000, 2000, 5000), the system determines the best combination of packs to fulfill any order following these rules:

1. Only whole packs can be sent — packs cannot be broken open
2. Minimize the total number of items shipped (highest priority)
3. Minimize the number of packs used (secondary priority)

## Prerequisites

- **Go** 1.23+
- **Node.js** 22+ and npm
- **Docker** (optional, for containerized deployment)
- **Make** (optional, for convenience commands)

## Project Structure

```
cmd/server/main.go         Entry point — wires dependencies, starts HTTP server
internal/calculator/       Core pack calculation algorithm
internal/handler/          HTTP request handlers
internal/store/            Thread-safe in-memory pack size storage
frontend/                  React + TypeScript frontend (Vite)
web/                       Embedded static files (built frontend output)
Dockerfile                 Multi-stage container build
Makefile                   Build/test/run convenience targets
```

## Running Locally

### Quick start with Make

```bash
make run
```

This builds the frontend, compiles the Go binary, and starts the server on http://localhost:8080.

### Manual steps

```bash
# 1. Build the frontend
cd frontend
npm ci
npm run build
cd ..

# 2. Build and run the Go server
go build -o pack-calculator ./cmd/server
./pack-calculator
```

The application will be available at http://localhost:8080.

## Running Tests

```bash
# Run all Go tests
make test

# Or directly
go test ./internal/... -v
```

## Docker

### Prerequisites for Docker

- [Docker Desktop](https://www.docker.com/products/docker-desktop/) installed and running
- On Windows: WSL2 enabled (Docker Desktop will prompt you to install it)

### Build and run with docker-compose (recommended)

```bash
docker-compose up --build
```

This builds the image and starts the container in one command.  
The application will be available at http://localhost:8080.  
Press `Ctrl+C` to stop.

### Build and run manually

```bash
# Build the image
docker build -t pack-calculator .

# Run the container
docker run --rm -p 8080:8080 pack-calculator
```

### Using Make shortcuts

```bash
make docker-build    # Build the Docker image
make docker-run      # Run the container on port 8080
```

The application will be available at http://localhost:8080.

### How the Dockerfile works

The Dockerfile uses a multi-stage build for a minimal production image:

1. **Stage 1 (Node)** — Installs npm dependencies and builds the React frontend
2. **Stage 2 (Go)** — Compiles the Go binary with the embedded frontend assets
3. **Stage 3 (Alpine)** — Copies only the compiled binary into a ~15MB runtime image

## API Documentation

### Get Pack Sizes

```bash
curl http://localhost:8080/api/packs
```

Response:
```json
{"sizes": [250, 500, 1000, 2000, 5000]}
```

### Update Pack Sizes

```bash
curl -X PUT http://localhost:8080/api/packs \
  -H "Content-Type: application/json" \
  -d '{"sizes": [250, 500, 1000, 2000, 5000]}'
```

### Calculate Packs

```bash
curl -X POST http://localhost:8080/api/calculate \
  -H "Content-Type: application/json" \
  -d '{"items": 501}'
```

Response:
```json
{"packs": {"250": 1, "500": 1}}
```

### Example Results (default pack sizes)

| Items Ordered | Packs                          |
|--------------|--------------------------------|
| 1            | 1 x 250                       |
| 250          | 1 x 250                       |
| 251          | 1 x 500                       |
| 501          | 1 x 500, 1 x 250              |
| 12001        | 2 x 5000, 1 x 2000, 1 x 250   |

## Algorithm

For a given order of `n` items, the algorithm searches for the smallest achievable total `s >= n` that can be exactly represented as a sum of the available pack sizes. Among solutions with the same total, it picks the one using the fewest packs. The search range is bounded to `[n, n + max_pack_size)`, ensuring efficient computation.

## Environment Variables

| Variable | Default | Description         |
|----------|---------|---------------------|
| `PORT`   | `8080`  | HTTP server port    |
