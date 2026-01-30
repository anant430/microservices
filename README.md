# Microservices Network Traffic Sniffer

A Go-based network traffic sniffer that captures, parses, and stores HTTP/HTTPS traffic data with monitoring capabilities using Prometheus and Grafana.

## Features

- 🔍 **Network Traffic Capture**: Real-time packet sniffing using `gopacket`
- 🌐 **HTTP/HTTPS Protocol Support**: Parses HTTP and TLS traffic on configurable ports
- 💾 **MongoDB Storage**: Persists captured traffic data and service dependencies
- 📊 **Monitoring**: Integrated with Prometheus and Grafana for metrics visualization
- 🐳 **Docker Support**: Fully containerized setup with Docker Compose
- 🔌 **REST API**: Query captured traffic and service dependencies

## Architecture

```
┌─────────────┐
│   Sniffer   │ ← Captures network packets
└──────┬──────┘
       │
       ↓
┌─────────────┐
│   Parser    │ ← Parses HTTP/TLS protocols
└──────┬──────┘
       │
       ↓
┌─────────────┐
│   Storage   │ ← Stores in MongoDB
└──────┬──────┘
       │
       ↓
┌─────────────┐     ┌─────────────┐
│  REST API   │ ←→  │  Grafana    │
└─────────────┘     └─────────────┘
                           ↑
                           │
                    ┌──────┴──────┐
                    │ Prometheus  │
                    └─────────────┘
```

## Prerequisites

- Go 1.24.3 or higher
- Docker and Docker Compose
- libpcap (for packet capture)
  - **Linux**: `sudo apt-get install libpcap-dev`
  - **macOS**: `brew install libpcap`
  - **Windows**: [WinPcap](https://www.winpcap.org/) or [Npcap](https://npcap.com/)

## Installation

### Clone the Repository

```bash
git clone https://github.com/Anant430/microservices.git
cd microservices
```

### Install Dependencies

```bash
go mod download
```

## Usage

### Running with Docker Compose

The easiest way to run the entire stack:

```bash
docker-compose up -d
```

This will start:
- **MongoDB** on port `27017`
- **Prometheus** on port `9090`
- **Grafana** on port `3000`
- **Sniffer** service with packet capture capabilities

### Running Locally

1. **Start MongoDB** (or use Docker):
   ```bash
   docker run -d -p 27017:27017 -v ./mongo-data:/data/db mongo
   ```

2. **Run the Sniffer**:
   ```bash
   go run ./cmd/sniffer/main.go -iface <network-interface> -ports "80 or 443" -snaplen 1600 -timeout 30
   ```

   **Parameters**:
   - `-iface`: Network interface to capture from (e.g., `eth0`, `en0`, `Wi-Fi`)
   - `-ports`: BPF port filter (default: `"80 or 443"`)
   - `-snaplen`: Snap length for packet capture (default: `1600`)
   - `-timeout`: Timeout in seconds (default: `30`)

   **Example**:
   ```bash
   # Linux/macOS
   sudo go run ./cmd/sniffer/main.go -iface eth0 -ports "80 or 443 or 8080"
   
   # Windows
   go run ./cmd/sniffer/main.go -iface "Ethernet" -ports "80 or 443"
   ```

   > **Note**: Root/admin privileges may be required for packet capture.

### Finding Your Network Interface

**Linux**:
```bash
ip link show
```

**macOS**:
```bash
ifconfig
```

**Windows**:
```powershell
Get-NetAdapter
```

## API Endpoints

The sniffer exposes a REST API (configured via `gorilla/mux`):

- `GET /api/events` - Retrieve captured network events
- `GET /api/dependencies` - Query service dependencies
- `GET /api/logs` - Access stored log entries

> **Note**: See `internal/handler/handler.go` for complete API documentation.

## Monitoring

### Prometheus

Access Prometheus at `http://localhost:9090` to:
- View captured metrics
- Run PromQL queries
- Monitor sniffer performance

### Grafana

Access Grafana at `http://localhost:3000` (default credentials: `admin/admin`) to:
- Visualize traffic patterns
- Create custom dashboards
- Set up alerts

Pre-configured dashboards are available in `deployments/grafana/dashboards/`.

## Project Structure

```
.
├── cmd/
│   └── sniffer/          # Main application entry point
├── configs/              # Configuration management
├── internal/
│   ├── capture/          # Packet capture logic
│   ├── db/               # Database connections
│   ├── handler/          # HTTP API handlers
│   ├── logging/          # Logging utilities
│   ├── model/            # Data models
│   ├── parser/           # Protocol parsers (HTTP, TLS)
│   ├── storage/          # Storage layer
│   └── utils/            # Utility functions
├── deployments/
│   ├── Dockerfile.sniffer
│   ├── prometheus.yml
│   └── grafana/          # Grafana provisioning
├── docs/                 # Documentation
├── mongo-data/           # MongoDB data directory
└── docker-compose.yml
```

## Configuration

### Environment Variables

Configure the application using environment variables:

- `MONGO_URI`: MongoDB connection string (default: `mongodb://localhost:27017`)
- `MONGO_DATABASE`: Database name
- `API_PORT`: REST API port (default: `8080`)

### MongoDB

MongoDB configuration is handled in `configs/config.go`. Modify connection settings as needed.

## Development

### Building

```bash
go build -o sniffer ./cmd/sniffer
```

### Testing

```bash
go test ./...
```

## Data Models

### Event
Represents a captured network event with source/destination IPs, ports, protocols, and timestamps.

### LogEntry
Structured log entries for captured traffic analysis.

### Dependencies
Tracks inter-service communication patterns and dependencies.

See `internal/model/` for complete model definitions.

## Troubleshooting

### Permission Denied Errors
Packet capture requires elevated privileges:
```bash
# Linux/macOS
sudo go run ./cmd/sniffer/main.go -iface eth0

# Windows (run as Administrator)
go run ./cmd/sniffer/main.go -iface "Ethernet"
```

### No Packets Captured
- Verify the correct network interface with `ifconfig` or `ip link`
- Check BPF filter syntax
- Ensure traffic is flowing on the specified ports
- Verify firewall settings

### MongoDB Connection Issues
- Ensure MongoDB is running: `docker ps`
- Check connection string in `configs/config.go`
- Verify network connectivity to MongoDB

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the LICENSE file for details.

## Acknowledgments

- [gopacket](https://github.com/google/gopacket) - Packet processing library
- [MongoDB Go Driver](https://github.com/mongodb/mongo-go-driver) - MongoDB client
- [Gorilla Mux](https://github.com/gorilla/mux) - HTTP router
- [Prometheus](https://prometheus.io/) - Monitoring system
- [Grafana](https://grafana.com/) - Analytics platform

## Contact

Anant430 - [GitHub Profile](https://github.com/Anant430)

Project Link: [https://github.com/Anant430/microservices](https://github.com/Anant430/microservices)
