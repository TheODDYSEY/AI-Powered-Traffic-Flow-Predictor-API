# Quick Start Guide

Get the Traffic Flow Predictor API up and running in minutes!

## 🚀 Option 1: Docker Compose (Easiest)

### Prerequisites
- Docker Desktop installed
- Docker Compose installed

### Steps

1. **Start all services:**
```bash
docker-compose up -d
```

2. **Wait for services to be ready (about 30 seconds):**
```bash
docker-compose logs -f app
```

3. **Test the API:**
```bash
# Health check
curl http://localhost:8080/health

# Make a prediction
curl -X POST http://localhost:8080/predict-traffic \
  -H "Content-Type: application/json" \
  -d '{
    "intersection_id": "A1",
    "timestamp": "2025-10-26T18:00:00Z",
    "vehicles": 75
  }'
```

4. **View logs:**
```bash
docker-compose logs -f
```

5. **Stop services:**
```bash
docker-compose down
```

---

## 💻 Option 2: Local Development

### Prerequisites
- Go 1.21 or higher
- PostgreSQL 15
- Redis 7
- Make (optional)

### Steps

1. **Install dependencies:**
```bash
go mod download
```

2. **Set up environment:**
```bash
cp .env.example .env
```

Edit `.env` with your database and Redis configuration.

3. **Start PostgreSQL and Redis:**
```bash
# Using Docker
docker-compose up -d postgres redis

# Or use your local installations
```

4. **Run database migrations:**
```bash
# Connect to PostgreSQL and run init.sql
psql -U user -d traffic_db -f init.sql
```

5. **Run the application:**
```bash
# Using Make
make run

# Or directly
go run cmd/main.go
```

6. **Test the API:**
```bash
# Using PowerShell test script
.\scripts\test-api.ps1

# Or using bash
bash scripts/test-api.sh
```

---

## 🧪 Running Tests

```bash
# Run all tests
make test

# Run tests with coverage
make test-coverage

# Run specific package tests
go test -v ./pkg/model/...
```

---

## 📊 Monitoring

### View Metrics
```bash
curl http://localhost:8080/metrics
```

### View Logs
```bash
# Docker
docker-compose logs -f app

# Local
# Logs are printed to stdout
```

---

## 🔧 Common Commands

### Using Make

```bash
make help           # Show all available commands
make build          # Build the application
make run            # Run locally
make test           # Run tests
make docker-up      # Start Docker services
make docker-down    # Stop Docker services
make clean          # Clean build artifacts
```

### Manual Commands

```bash
# Build
go build -o traffic-api ./cmd/main.go

# Run
./traffic-api

# Test
go test ./...

# Format code
go fmt ./...

# Lint
golangci-lint run
```

---

## 📝 Example API Calls

### 1. Predict Traffic (Morning Rush)
```bash
curl -X POST http://localhost:8080/predict-traffic \
  -H "Content-Type: application/json" \
  -d '{
    "intersection_id": "Downtown-Main",
    "timestamp": "2025-10-26T08:30:00Z",
    "vehicles": 120
  }'
```

### 2. Predict Traffic (Evening Rush)
```bash
curl -X POST http://localhost:8080/predict-traffic \
  -H "Content-Type: application/json" \
  -d '{
    "intersection_id": "Highway-101",
    "timestamp": "2025-10-26T17:45:00Z",
    "vehicles": 200
  }'
```

### 3. Get Traffic History
```bash
curl "http://localhost:8080/traffic-history?intersection_id=Downtown-Main&page=1&limit=10"
```

### 4. Get City Statistics
```bash
curl "http://localhost:8080/stats?hours=24"
```

---

## 🐛 Troubleshooting

### Port Already in Use
```bash
# Change the port in docker-compose.yml or .env
# Default is 8080
```

### Database Connection Failed
```bash
# Check if PostgreSQL is running
docker-compose ps

# View PostgreSQL logs
docker-compose logs postgres

# Restart PostgreSQL
docker-compose restart postgres
```

### Redis Connection Failed
```bash
# Check if Redis is running
docker-compose ps

# View Redis logs
docker-compose logs redis

# Restart Redis
docker-compose restart redis
```

### Build Errors
```bash
# Clean and rebuild
make clean
go mod tidy
go mod download
make build
```

---

## 🎯 Next Steps

1. **Explore the API**: Check out [API_DOCUMENTATION.md](API_DOCUMENTATION.md) for detailed endpoint documentation
2. **Run the test suite**: Execute `.\scripts\test-api.ps1` (Windows) or `bash scripts/test-api.sh` (Linux/Mac)
3. **Monitor metrics**: Visit `http://localhost:8080/metrics` to see Prometheus metrics
4. **Check the code**: Explore the well-structured codebase in `pkg/` directory
5. **Customize**: Modify the ML model weights in `pkg/model/traffic.go` for your use case

---

## 📚 Additional Resources

- [README.md](README.md) - Full project documentation
- [API_DOCUMENTATION.md](API_DOCUMENTATION.md) - Complete API reference
- [Makefile](Makefile) - Available build commands

---

## 💡 Tips

- **Cache Testing**: Make the same prediction twice to see caching in action
- **Concurrency**: The API uses 10 worker goroutines for concurrent processing
- **Performance**: Check cache hit rate in metrics to optimize TTL
- **Development**: Use `ENV=development` for detailed logs

---

## 🆘 Getting Help

If you encounter issues:
1. Check the logs: `docker-compose logs -f`
2. Verify services are healthy: `curl http://localhost:8080/health`
3. Review the troubleshooting section above
4. Open an issue on GitHub

---

**Happy coding! 🚀**

