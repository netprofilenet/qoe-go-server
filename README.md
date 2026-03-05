# qoe-go-server

HTTP test server for measuring network quality — bandwidth, latency, and packet loss. Built with Go, Gin, and Pion WebRTC.

Used by [qoe-js](https://github.com/netprofilenet/qoe-js) (browser) and [qoe-go](https://github.com/netprofilenet/qoe-go) (CLI/Go).

## Quick Start

### Docker

```bash
docker run -p 3000:3000 ghcr.io/netprofilenet/qoe-go-server:latest
```

Open http://localhost:3000 for the built-in test UI.

### Docker Compose

```yaml
services:
  qoe-server:
    image: ghcr.io/netprofilenet/qoe-go-server:latest
    ports:
      - "3000:3000"
    environment:
      - SERVER_ID=my-server
      - SERVER_LOCATION=US East
    restart: unless-stopped
```

### Build from Source

```bash
go build -o qoe-server ./cmd/qoe-server
./qoe-server --port 3000
```

## Configuration

| Flag | Env Var | Default | Description |
|---|---|---|---|
| `--host` | — | `0.0.0.0` | Bind address |
| `--port` | `HTTP_PORT` | `3000` | Listen port |
| `--server-id` | `SERVER_ID` | `local` | Server identifier |
| `--location` | `SERVER_LOCATION` | `Local Server` | Location label |
| `--debug` | — | `false` | Verbose logging |

## API Endpoints

| Method | Path | Description |
|---|---|---|
| `GET` | `/__down?bytes=N` | Download test (max 250 MB) |
| `POST` | `/__up` | Upload test |
| `GET` | `/__latency` | Latency probe |
| `GET` | `/__info` | Server metadata |
| `GET` | `/__health` | Health check |
| `GET` | `/signaling` | WebRTC signaling (WebSocket) |

CORS is open (`*`) on all endpoints.

## Client Libraries

- **Browser:** [@netprofile/qoe-js](https://github.com/netprofilenet/qoe-js) — `npm install @netprofile/qoe-js`
- **Go / CLI:** [qoe-go](https://github.com/netprofilenet/qoe-go) — `go install github.com/netprofile/qoe-go/cmd/qoe@latest`

## License

[MIT](LICENSE)
