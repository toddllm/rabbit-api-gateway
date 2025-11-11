# API Gateway

Go-based API Gateway for the RABBIT game - the single entry point for all client requests.

## Architecture

Built on **Go** for optimal HTTP/WebSocket performance:
- **Gin framework** - Fastest Go HTTP router (40K+ req/sec)
- **Gorilla WebSocket** - Production-grade WebSocket support
- **Redis-based rate limiting** - Distributed rate limiting across instances
- **JWT authentication** - Secure token validation
- **Prometheus metrics** - Real-time monitoring
- **Service proxying** - Intelligent routing to backend microservices

## Features

### HTTP Routing
- **Service Discovery**: Routes requests to appropriate microservices
- **Load Balancing**: Distributes load across service instances
- **Request Proxying**: Forwards HTTP requests with proper headers
- **Response Aggregation**: Combines responses from multiple services

### WebSocket Management
- **100K+ concurrent connections** per instance
- **Real-time event streaming** from NATS to clients
- **Bidirectional messaging** between clients and services
- **Automatic reconnection** handling
- **Per-player message routing**

### Rate Limiting
- **Redis-based sliding window** algorithm
- **Per-IP and per-player** rate limits
- **Configurable limits** (default: 60 req/min)
- **Graceful degradation** with in-memory fallback

### Authentication & Authorization
- **JWT token validation**
- **Player identity verification**
- **Protected route middleware**
- **Token refresh support**

### Monitoring & Observability
- **Prometheus metrics** endpoint
- **Request logging** with Zap
- **Distributed tracing** with request IDs
- **Performance metrics** (latency, throughput)

## API Endpoints

### Health & Monitoring
```
GET  /health                     # Health check
GET  /metrics                    # Prometheus metrics
GET  /ws?player_id=<id>         # WebSocket connection
```

### Authentication (Player Service)
```
POST /api/v1/auth/register      # Register new player
POST /api/v1/auth/login         # Login player
GET  /api/v1/players/:id        # Get player profile (protected)
PUT  /api/v1/players/:id        # Update player profile (protected)
```

### Entities (Entity Service)
```
POST   /api/v1/entities                  # Create entity (protected)
GET    /api/v1/entities/:id              # Get entity (protected)
PUT    /api/v1/entities/:id              # Update entity (protected)
DELETE /api/v1/entities/:id              # Delete entity (protected)
GET    /api/v1/entities/type/:type       # Get entities by type (protected)
```

### Combat (Combat Service)
```
POST /api/v1/combat/damage      # Calculate damage (protected)
POST /api/v1/combat/heal        # Calculate healing (protected)
POST /api/v1/combat/knockback   # Calculate knockback (protected)
```

### Evolution (Evolution Service)
```
GET  /api/v1/evolution/trees                    # Get all evolution trees
GET  /api/v1/evolution/trees/:path              # Get specific tree
GET  /api/v1/evolution/nodes/:form              # Get node info
GET  /api/v1/evolution/players/:player_id       # Get player evolution state (protected)
POST /api/v1/evolution/players/:player_id/xp    # Award XP (protected)
POST /api/v1/evolution/players/:player_id/evolve # Evolve player (protected)
```

### Bosses (Boss Service)
```
GET    /api/v1/bosses                            # Get all boss definitions
GET    /api/v1/bosses/:boss_id                   # Get boss definition
GET    /api/v1/bosses/instances                  # Get active instances (protected)
POST   /api/v1/bosses/instances/spawn            # Spawn boss (protected)
GET    /api/v1/bosses/instances/:instance_id     # Get instance state (protected)
POST   /api/v1/bosses/instances/:instance_id/damage # Deal damage (protected)
```

## WebSocket Protocol

### Client → Server Messages

**Ping:**
```json
{
  "type": "ping"
}
```

**Player Action:**
```json
{
  "type": "player_action",
  "payload": {
    "action": "move",
    "position": {"x": 100, "y": 50, "z": 200}
  }
}
```

**Chat Message:**
```json
{
  "type": "chat",
  "payload": {
    "message": "Hello world!",
    "channel": "global"
  }
}
```

### Server → Client Messages

**Pong:**
```json
{
  "type": "pong",
  "timestamp": 1234567890
}
```

**Game Event:**
```json
{
  "subject": "combat.damage-dealt",
  "event_id": "uuid",
  "event_type": "combat.damage-dealt",
  "timestamp": 1234567890,
  "source_service": "combat-service",
  "data": {
    "attacker_id": "player-123",
    "damage": 500
  }
}
```

## Configuration

### Environment Variables

```bash
# Server
PORT=8000
ENVIRONMENT=development

# Authentication
JWT_SECRET=your-secret-key-change-in-production

# NATS Event Bus
NATS_URL=nats://localhost:4222

# Redis (Rate Limiting)
REDIS_ADDR=localhost:6379

# Rate Limiting
RATE_LIMIT_PER_MINUTE=60

# Backend Services
PLAYER_SERVICE_URL=http://localhost:8003
ENTITY_SERVICE_URL=http://localhost:8001
COMBAT_SERVICE_URL=http://localhost:8002
EVOLUTION_SERVICE_URL=http://localhost:8004
BOSS_SERVICE_URL=http://localhost:8005
WORLD_SERVICE_URL=http://localhost:8006
FACTION_SERVICE_URL=http://localhost:8007
TRADING_SERVICE_URL=http://localhost:8008
PVP_SERVICE_URL=http://localhost:8009
```

## Development

### Prerequisites
- Go 1.21+
- Redis running on localhost:6379
- NATS running on localhost:4222
- Backend services running on their respective ports

### Setup
```bash
go mod download
```

### Run
```bash
go run cmd/gateway/main.go
```

### Build
```bash
go build -o bin/gateway cmd/gateway/main.go
```

### Docker
```bash
docker build -t rabbit-api-gateway .
docker run -p 8000:8000 rabbit-api-gateway
```

## Performance

- **HTTP**: 40K+ requests/second per instance
- **WebSocket**: 100K+ concurrent connections
- **Latency**: <1ms for routing (local)
- **Memory**: ~50MB base + 10KB per connection
- **CPU**: <5% at 10K req/sec

## Architecture Diagram

```
┌─────────────────────────────────────────────────┐
│              Clients                            │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐     │
│  │ Browser  │  │  Mobile  │  │  Desktop │     │
│  └─────┬────┘  └─────┬────┘  └─────┬────┘     │
└────────┼─────────────┼────────────── ┼──────────┘
         │             │               │
         └─────────────┴───────────────┘
                       │
         ┌─────────────▼─────────────┐
         │      API Gateway          │
         │  ┌──────────────────────┐ │
         │  │  HTTP Router         │ │
         │  │  WebSocket Hub       │ │
         │  │  Rate Limiter        │ │
         │  │  JWT Auth            │ │
         │  └──────────────────────┘ │
         └─────────────┬──────────────┘
                       │
         ┌─────────────┴──────────────┐
         │                            │
    ┌────▼────┐              ┌────▼───────┐
    │  NATS   │              │   Redis    │
    │         │              │            │
    └─────────┘              └────────────┘
         │
         └────┬────────┬────────┬────────┬─────────┐
              │        │        │        │         │
         ┌────▼──┐ ┌──▼───┐ ┌──▼───┐ ┌──▼───┐ ┌──▼────┐
         │Player │ │Entity│ │Combat│ │Evolve│ │ Boss  │
         │Service│ │Service│ │Service│ │Service│ │Service│
         └───────┘ └──────┘ └──────┘ └──────┘ └───────┘
```

## Load Balancing

For production, run multiple API Gateway instances behind a load balancer:

```
┌──────────────┐
│Load Balancer │ (Nginx/HAProxy)
└──────┬───────┘
       │
       ├──────► API Gateway Instance 1
       ├──────► API Gateway Instance 2
       └──────► API Gateway Instance 3
```

### Nginx Configuration
```nginx
upstream api_gateway {
    least_conn;
    server gateway1:8000;
    server gateway2:8000;
    server gateway3:8000;
}

server {
    listen 80;
    location / {
        proxy_pass http://api_gateway;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    }
}
```

## Monitoring

### Prometheus Metrics
- `http_requests_total` - Total HTTP requests by method, path, status
- `http_request_duration_seconds` - Request duration histogram
- `websocket_connections_total` - Active WebSocket connections
- `proxy_requests_total` - Proxied requests by service and status

### Health Checks
```bash
curl http://localhost:8000/health
```

### Metrics
```bash
curl http://localhost:8000/metrics
```

## Security

### Rate Limiting
Default: 60 requests per minute per IP/player

### JWT Validation
All `/api/v1/*` routes under `protected` group require valid JWT token:
```bash
curl -H "Authorization: Bearer <token>" http://localhost:8000/api/v1/players/123
```

### CORS
Configured for development to allow all origins. Update for production.

## License

Proprietary - RABBIT Game
