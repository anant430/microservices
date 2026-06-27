# Microservices Network Traffic Sniffer

A Go-based network traffic sniffer and HTTP/dependency logging service built with `gopacket`, `gorilla/mux`, and MongoDB, packaged with Docker Compose for local orchestration alongside Prometheus and Grafana.

---

## Table of Contents

- [Overview](#overview)
- [Architecture](#architecture)
- [Prerequisites](#prerequisites)
- [Quick Start](#quick-start)
  - [Running with Docker Compose](#running-with-docker-compose)
  - [Running Locally](#running-locally)
- [CLI Reference](#cli-reference)
- [Configuration](#configuration)
- [REST API](#rest-api)
- [Data Models & Storage](#data-models--storage)
- [Monitoring & Observability](#monitoring--observability)
- [Project Structure](#project-structure)
- [Known Limitations & Implementation Notes](#known-limitations--implementation-notes)
- [Maintainer](#maintainer)

---

## Overview

This service provides three primary capabilities:

- **Packet Capture (`internal/capture`)**: Live TCP packet capture on a configured network interface using `gopacket/pcap` with BPF port filtering.
- **Protocol Parsing (`internal/parser`)**: Lightweight payload inspection helpers for HTTP request/response lines (`ParseHTTP`) and TLS ClientHello SNI extraction (`ParseTLS`).
- **Traffic & Dependency Storage API (`internal/handler`, `internal/db`, `internal/storage`)**: HTTP JSON endpoints backed by MongoDB for recording `TrafficLog` events, querying logs by URL, and tracking upserted domain dependencies.

---

## Architecture

```mermaid
flowchart LR
    NIC["Network Interface (pcap)"] --> Capture["Packet Capture (internal/capture)"]
    Capture -->|Raw TCP packets| Logs["Stdout Packet Logs"]
    Parser["Protocol Parsers (internal/parser)"] -.->|HTTP / TLS SNI helpers| Capture

    Client["API Clients / Microservices"] -->|HTTP :8080| Router["HTTP Handlers (internal/handler)"]
    Router --> DB["MongoStore (internal/db)"]
    DB --> Mongo[("MongoDB :27017")]

    Prom["Prometheus :9090"] -->|Scrapes sniffer:8080| Router
    Grafana["Grafana :3000"] -->|PromQL datasource| Prom
```

---

## Prerequisites

- **Go**: `1.24.3` or higher (declared in [`go.mod`](go.mod))
- **Packet Capture Library (`libpcap`)**:
  - **Linux (Debian/Ubuntu)**: `sudo apt-get install -y libpcap-dev`
  - **macOS**: `brew install libpcap`
  - **Windows**: [Npcap](https://npcap.com/) (recommended) or WinPcap
- **MongoDB**: Local instance or Docker container on port `27017`
- **Docker & Docker Compose** *(optional, for containerized stack)*

---

## Quick Start

### Running with Docker Compose

1. Clone the repository:
   ```bash
   git clone https://github.com/anant430/microservices.git
   cd microservices
   ```

2. Start the stack (`mongodb`, `prometheus`, `grafana`, `sniffer`):
   ```bash
   docker-compose up -d
   ```

   Exposed service ports from [`docker-compose.yml`](docker-compose.yml):
   | Service | Port | Notes |
   | --- | --- | --- |
   | `mongodb` | `27017` | Persists data to `./mongo-data` (git-ignored) |
   | `prometheus` | `9090` | Configured via [`deployments/prometheus.yml`](deployments/prometheus.yml) |
   | `grafana` | `3000` | Provisioned with Prometheus datasource |
   | `sniffer` | `8080` *(internal)* | Built from [`deployments/Dockerfile.sniffer`](deployments/Dockerfile.sniffer) with `NET_ADMIN` |

3. Inspect logs or stop the stack:
   ```bash
   docker-compose logs -f sniffer
   docker-compose down
   ```

### Running Locally

1. **Start MongoDB**:
   ```bash
   docker run -d --name sniffer-mongo -p 27017:27017 mongo
   ```

2. **Install Go dependencies**:
   ```bash
   go mod download
   ```

3. **Discover your network interface name**:
   Run the included interface discovery helper ([`test.go`](test.go)):
   ```bash
   go run ./test.go
   ```
   Or inspect adapters directly:
   - **Linux**: `ip link show`
   - **macOS**: `ifconfig`
   - **Windows (PowerShell)**: `Get-NetAdapter`

4. **Run the sniffer & API server**:
   ```bash
   # Linux / macOS (root or CAP_NET_RAW/CAP_NET_ADMIN required for live capture)
   sudo go run ./cmd/sniffer/main.go -iface eth0 -ports "80 or 443" -snaplen 1600 -timeout 30

   # Windows (run PowerShell as Administrator; use the pcap device name from test.go)
   go run ./cmd/sniffer/main.go -iface "\Device\NPF_{...}" -ports "80 or 443"
   ```

5. **Build a binary**:
   ```bash
   go build -o sniffer ./cmd/sniffer
   ```

---

## CLI Reference

Flags defined in [`cmd/sniffer/main.go`](cmd/sniffer/main.go):

| Flag | Type | Default | Description |
| --- | --- | --- | --- |
| `-iface` | `string` | `""` | Network interface name passed to `pcap.OpenLive` |
| `-ports` | `string` | `"80 or 443"` | Port expression interpolated into BPF filter `tcp and port (<ports>)` |
| `-snaplen` | `int` | `1600` | Maximum bytes captured per packet (`int32`) |
| `-timeout` | `int` | `30` | Packet buffer timeout in seconds |

---

## Configuration

| Variable | Default | Used By | Notes |
| --- | --- | --- | --- |
| `MONGODB_URI` | `mongodb://localhost:27017` | [`configs/config.go`](configs/config.go) | Used by `storage.InitMongo` in `cmd/sniffer/main.go` |

- HTTP server listens on `:8080`.
- See [Known Limitations & Implementation Notes](#known-limitations--implementation-notes) regarding `db.NewMongoClient()` and router wiring.

---

## REST API

Routes defined in [`internal/handler/handler.go`](internal/handler/handler.go):

### `POST /insert`

Records a traffic log entry and updates the corresponding domain dependency when `url` starts with `http`.

**Request Body** (`application/json`):
```json
{
  "source_ip": "10.0.0.12",
  "dest_ip": "93.184.216.34",
  "url": "http://example.com/health",
  "method": "GET",
  "status_code": 200
}
```

**Response** (`201 Created`):
```json
{"status":"ok"}
```

**Example**:
```bash
curl -X POST http://localhost:8080/insert \
  -H "Content-Type: application/json" \
  -d '{"source_ip":"10.0.0.12","dest_ip":"93.184.216.34","url":"http://example.com","method":"GET","status_code":200}'
```

---

### `GET /query`

Queries stored traffic logs filtered by exact `url` match.

**Query Parameters**:
- `url` *(string)* — exact URL to filter by (e.g., `http://example.com`)

**Response** (`200 OK`, `application/json`):
```json
[
  {
    "source_ip": "10.0.0.12",
    "dest_ip": "93.184.216.34",
    "url": "http://example.com",
    "method": "GET",
    "status_code": 200,
    "timestamp": "2026-07-06T12:00:00Z"
  }
]
```

**Example**:
```bash
curl "http://localhost:8080/query?url=http://example.com"
```

---

### `GET /dependencies`

Returns all tracked external service dependencies from MongoDB.

**Response** (`200 OK`, `application/json`):
```json
[
  {
    "domain": "example.com",
    "first_seen": "0001-01-01T00:00:00Z",
    "last_seen": "0001-01-01T00:00:00Z",
    "total_requests": 0,
    "status_codes": null
  }
]
```

**Example**:
```bash
curl http://localhost:8080/dependencies
```

---

## Data Models & Storage

The application defines models in [`internal/model/`](internal/model/):

| Struct | File | Purpose |
| --- | --- | --- |
| `TrafficLog` | [`internal/model/model.go`](internal/model/model.go) | Primary HTTP/HTTPS traffic log document |
| `UniqueDependency` | [`internal/model/model.go`](internal/model/model.go) | Aggregated dependency schema (`request_count`, `status_samples`) |
| `ServiceHealth` | [`internal/model/model.go`](internal/model/model.go) | Reserved model for service health tracking |
| `Dependency` | [`internal/model/dependencies.go`](internal/model/dependencies.go) | Dependency record returned by `MongoStore.GetAllDependencies` |
| `TrafficEvent` | [`internal/model/event.go`](internal/model/event.go) | Normalized traffic event struct |
| `LogEntry` | [`internal/model/log_entry.go`](internal/model/log_entry.go) | Structured log entry struct |

**MongoDB Databases & Collections**:
- `db.NewMongoClient()` ([`internal/db/mongo.go`](internal/db/mongo.go)) uses database `traffic_monitor` with collections `traffic_logs` and `unique_dependencies`.
- `storage.InitMongo()` ([`internal/storage/storage.go`](internal/storage/storage.go)) connects to database `sniffer` and creates indexes on `traffic_logs` (`url`, `status_code`, `timestamp`).

Additional model notes are available in [`docs/internal/model/`](docs/internal/model/model.md).

---

## Monitoring & Observability

- **Prometheus**: Configured in [`deployments/prometheus.yml`](deployments/prometheus.yml) with a `10s` scrape interval targeting `sniffer:8080`. UI available at `http://localhost:9090`.
- **Grafana**: Provisioned with the Prometheus datasource via [`deployments/grafana/datasources/datasource.yml`](deployments/grafana/datasources/datasource.yml). UI available at `http://localhost:3000`.

---

## Project Structure

```text
.
├── cmd/
│   └── sniffer/
│       └── main.go                  # Entry point, flags, DB init, HTTP server
├── configs/
│   └── config.go                    # Environment config (MONGODB_URI)
├── deployments/
│   ├── Dockerfile.sniffer           # Go 1.24.3 container image for sniffer
│   ├── prometheus.yml               # Prometheus scrape config
│   └── grafana/
│       ├── dashboards/
│       │   └── dashboard.yml
│       └── datasources/
│           └── datasource.yml       # Prometheus datasource provisioning
├── docs/
│   └── internal/
│       └── model/                   # Model reference docs
├── internal/
│   ├── capture/
│   │   └── sniffer.go               # gopacket/pcap live TCP capture
│   ├── db/
│   │   ├── dependencies.go          # Dependency aggregation helpers
│   │   └── mongo.go                 # MongoStore client & CRUD operations
│   ├── handler/
│   │   └── handler.go               # HTTP handlers (/insert, /query, /dependencies)
│   ├── logging/
│   │   └── logger.go                # File logger helper
│   ├── model/                       # TrafficLog, Dependency, Event, LogEntry structs
│   ├── parser/
│   │   ├── http.go                  # HTTP line parser
│   │   ├── parser.go                # TCP payload dispatcher (ports 80 / 443)
│   │   └── tls.go                   # TLS ClientHello SNI parser
│   ├── storage/
│   │   └── storage.go               # Legacy global Mongo init & index setup
│   └── utils/
│       └── utils.go                 # RFC3339 timestamp helper
├── docker-compose.yml               # Local stack (MongoDB, Prometheus, Grafana, Sniffer)
├── go.mod
├── go.sum
├── output.json                      # Sample traffic log JSON array
└── test.go                          # pcap network interface discovery utility
```

---

## Known Limitations & Implementation Notes

Before deploying to a production environment, address the following gaps present in the current codebase:

1. **HTTP Router Binding ([`cmd/sniffer/main.go`](cmd/sniffer/main.go#L49-L54))**: `handler.RegisterRoutes(r, h)` registers routes on `r := mux.NewRouter()`, while `http.ListenAndServe(":8080", nil)` passes `nil` (`http.DefaultServeMux`) instead of `r`. Pass `r` to `http.ListenAndServe(":8080", r)` to expose `/insert`, `/query`, and `/dependencies`.
2. **MongoDB URI & Dual Stores**: `storage.InitMongo(mongoURI)` uses `MONGODB_URI` (`sniffer` database), whereas `db.NewMongoClient()` hardcodes `"mongodb://localhost:27017"` (`traffic_monitor` database). In Docker Compose, `sniffer` needs `MONGODB_URI=mongodb://mongodb:27017` wired into `db.NewMongoClient()`.
3. **Packet Capture & Parser Pipeline**: `internal/capture/sniffer.go` currently logs TCP 4-tuple lines (`[PACKET] ...`) and does not yet invoke `parser.ParsePacket` or persist captured packets automatically into `MongoStore`.
4. **Prometheus `/metrics` Endpoint & Port Exposure**: [`deployments/prometheus.yml`](deployments/prometheus.yml) targets `sniffer:8080`, but no `/metrics` handler is registered yet and port `8080` is not published on the host in [`docker-compose.yml`](docker-compose.yml).
5. **Authentication, TLS, & Tests**: API routes have no authentication/rate limiting, `Dockerfile.sniffer` runs `go run` rather than a compiled binary, `docker-compose.yml` mounts `./mongo-data` while declaring an unused `mongo_data` volume, and no `*_test.go` unit/integration tests or `LICENSE` file exist yet.

---

## Maintainer

- **Anant430** — [GitHub Profile](https://github.com/anant430)
- **Repository**: [github.com/anant430/microservices](https://github.com/anant430/microservices)
