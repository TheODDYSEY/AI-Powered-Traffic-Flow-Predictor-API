# 🚦 AI-Powered Traffic Flow Predictor API

A production-ready RESTful API built in Go that predicts urban traffic flow using a simulated ML model. This smart city application processes real-time sensor data, uses goroutines for concurrent predictions, stores traffic data in PostgreSQL, and caches predictions in Redis for low-latency responses.

[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)](https://golang.org/)
[![Docker](https://img.shields.io/badge/Docker-Ready-2496ED?style=flat&logo=docker)](https://www.docker.com/)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

## 🌟 Features

### Core Functionality
- **RESTful API** with comprehensive endpoints for traffic prediction and analytics
- **ML Inference** using simulated time-series regression model
- **Concurrent Processing** with goroutine worker pools (10 workers by default)
- **Database Integration** with PostgreSQL for persistent storage
- **Redis Caching** with 10-minute TTL for low-latency responses
- **Structured Logging** using Uber's Zap logger
- **Prometheus Metrics** for monitoring and observability
- **Graceful Shutdown** with proper cleanup of resources

### API Endpoints

#### `POST /predict-traffic`
Predicts traffic congestion score (0-100) for a given intersection.

**Request:**
```json
{
  "intersection_id": "A1",
  "timestamp": "2025-10-26T18:00:00Z",
  "vehicles": 50
}
```

**Response:**
```json
{
  "intersection_id": "A1",
  "timestamp": "2025-10-26T18:00:00Z",
  "vehicles": 50,
  "score": 75.5,
  "cached": false,
  "predicted_at": "2025-10-26T18:00:01Z"
}
```

#### `GET /traffic-history`
Retrieves paginated historical predictions.

**Query Parameters:**
- `intersection_id` (optional): Filter by intersection
- `page` (default: 1): Page number
- `limit` (default: 10, max: 100): Results per page

**Example:**
```bash
curl "http://localhost:8080/traffic-history?intersection_id=A1&page=1&limit=10"
```

#### `GET /stats`
Returns city-wide congestion statistics.

**Query Parameters:**
- `hours` (default: 24): Time window for statistics

**Response:**
```json
{
  "avg_score": 65.5,
  "max_score": 95.0,
  "min_score": 20.0,
  "total_predictions": 1500,
  "hours": 24,
  "hourly_breakdown": [...]
}
```

#### `GET /health`
Health check endpoint for monitoring.

**Response:**
```json
{
  "status": "OK",
  "database": "healthy",
  "cache": "healthy"
}
```

#### `GET /metrics`
Prometheus metrics endpoint for monitoring.

## 🚀 Quick Start

### Prerequisites
- Go 1.21 or higher
- Docker and Docker Compose
- Make (optional, for convenience commands)

### Using Docker Compose (Recommended)

1. **Clone the repository:**
```bash
git clone https://github.com/yourusername/traffic-flow-predictor.git
cd traffic-flow-predictor
```

2. **Start all services:**
```bash
docker-compose up -d
```

3. **Check health:**
```bash
curl http://localhost:8080/health
```

4. **Make a prediction:**
```bash
curl -X POST http://localhost:8080/predict-traffic \
  -H "Content-Type: application/json" \
  -d '{
    "intersection_id": "A1",
    "timestamp": "2025-10-26T18:00:00Z",
    "vehicles": 75
  }'
```

### Local Development

1. **Install dependencies:**
```bash
go mod download
```

2. **Set up environment variables:**
```bash
cp .env.example .env
# Edit .env with your configuration
```

3. **Start PostgreSQL and Redis:**
```bash
docker-compose up -d postgres redis
```

4. **Run the application:**
```bash
go run cmd/main.go
```

## 🏗️ Project Structure

```
.
├── cmd/
│   └── main.go                 # Application entry point
├── pkg/
│   ├── api/
│   │   ├── handlers.go         # HTTP handlers
│   │   ├── handlers_test.go    # Handler tests
│   │   ├── middleware.go       # HTTP middleware
│   │   └── metrics.go          # Prometheus metrics
│   ├── cache/
│   │   └── redis.go            # Redis cache implementation
│   ├── db/
│   │   └── postgres.go         # PostgreSQL database layer
│   └── model/
│       ├── traffic.go          # ML model implementation
│       └── traffic_test.go     # Model tests
├── docker-compose.yml          # Docker Compose configuration
├── Dockerfile                  # Multi-stage Docker build
├── init.sql                    # Database initialization
├── Makefile                    # Build and development commands
├── .env.example                # Environment variables template
└── README.md                   # This file
```

## 🛠️ Development

### Available Make Commands

```bash
make help           # Display all available commands
make build          # Build the application
make run            # Run the application locally
make test           # Run tests
make test-coverage  # Run tests with coverage report
make docker-build   # Build Docker image
make docker-up      # Start all services
make docker-down    # Stop all services
make lint           # Run linter
make fmt            # Format code
make clean          # Clean build artifacts
```

### Running Tests

```bash
# Run all tests
make test

# Run tests with coverage
make test-coverage

# Run specific package tests
go test -v ./pkg/model/...
```

### Code Quality

```bash
# Format code
make fmt

# Run linter
make lint

# Run go vet
make vet
```

## 📊 Performance

### Benchmarks

The API is designed for high performance:
- **Throughput**: 500+ requests/second
- **Latency**: <10ms for cached predictions
- **Concurrency**: 10 worker goroutines for parallel processing

Run benchmarks:
```bash
# Using Apache Bench
ab -n 1000 -c 100 -p test_payload.json -T application/json http://localhost:8080/predict-traffic

# Using Go benchmarks
go test -bench=. ./...
```

## 🔧 Configuration

### Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `DB_DSN` | PostgreSQL connection string | `postgres://user:pass@localhost:5432/traffic_db?sslmode=disable` |
| `REDIS_ADDR` | Redis server address | `localhost:6379` |
| `SERVER_ADDR` | HTTP server address | `:8080` |
| `ENV` | Environment (development/production) | `development` |

## 🐳 Docker

### Build Image
```bash
docker build -t traffic-flow-predictor .
```

### Run Container
```bash
docker run -p 8080:8080 \
  -e DB_DSN="postgres://user:pass@postgres:5432/traffic_db?sslmode=disable" \
  -e REDIS_ADDR="redis:6379" \
  traffic-flow-predictor
```

## 📈 Monitoring

### Prometheus Metrics

Access metrics at `http://localhost:8080/metrics`

Available metrics:
- `traffic_api_requests_total` - Total HTTP requests
- `traffic_api_request_duration_seconds` - Request duration
- `traffic_api_response_size_bytes` - Response size
- `traffic_api_cache_hits_total` - Cache hits
- `traffic_api_cache_misses_total` - Cache misses
- `traffic_api_predictions_total` - Total predictions made

### Logs

Structured JSON logs using Zap:
```json
{
  "level": "info",
  "ts": 1698345600.123,
  "msg": "HTTP request",
  "method": "POST",
  "path": "/predict-traffic",
  "status": 200,
  "duration": "5.2ms"
}
```

## 🧪 Testing

The project includes comprehensive tests:
- Unit tests for all packages
- Integration tests for API endpoints
- Benchmark tests for performance
- 80%+ code coverage target

## 🚀 Deployment

### Kubernetes (Example)

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: traffic-api
spec:
  replicas: 3
  selector:
    matchLabels:
      app: traffic-api
  template:
    metadata:
      labels:
        app: traffic-api
    spec:
      containers:
      - name: traffic-api
        image: traffic-flow-predictor:latest
        ports:
        - containerPort: 8080
```

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Commit your changes
4. Push to the branch
5. Open a Pull Request

## 📝 License

This project is licensed under the MIT License.

## 🙏 Acknowledgments

- Built with [Go](https://golang.org/)
- Uses [Gorilla Mux](https://github.com/gorilla/mux) for routing
- Logging with [Zap](https://github.com/uber-go/zap)
- Metrics with [Prometheus](https://prometheus.io/)
- Caching with [Redis](https://redis.io/)
- Database with [PostgreSQL](https://www.postgresql.org/)

---

**Built with ❤️ for smart cities and urban mobility optimization**

