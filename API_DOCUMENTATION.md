# API Documentation

## Base URL
```
http://localhost:8080
```

## Authentication
Currently, the API does not require authentication. In production, you should implement proper authentication and authorization.

---

## Endpoints

### 1. Health Check

Check the health status of the API and its dependencies.

**Endpoint:** `GET /health`

**Response:**
```json
{
  "status": "OK",
  "database": "healthy",
  "cache": "healthy"
}
```

**Status Codes:**
- `200 OK` - All services are healthy
- `503 Service Unavailable` - One or more services are degraded

**Example:**
```bash
curl http://localhost:8080/health
```

---

### 2. Predict Traffic

Predict traffic congestion score for a specific intersection.

**Endpoint:** `POST /predict-traffic`

**Request Body:**
```json
{
  "intersection_id": "A1",
  "timestamp": "2025-10-26T18:00:00Z",
  "vehicles": 50
}
```

**Request Fields:**
- `intersection_id` (string, required): Unique identifier for the intersection
- `timestamp` (string, required): ISO 8601 timestamp (RFC3339 format)
- `vehicles` (integer, required): Number of vehicles (must be >= 0)

**Response:**
```json
{
  "intersection_id": "A1",
  "timestamp": "2025-10-26T18:00:00Z",
  "vehicles": 50,
  "score": 75.5,
  "cached": false,
  "predicted_at": "2025-10-26T18:00:01.123Z"
}
```

**Response Fields:**
- `intersection_id`: Echo of the input intersection ID
- `timestamp`: Echo of the input timestamp
- `vehicles`: Echo of the input vehicle count
- `score`: Predicted congestion score (0-100)
  - 0-30: Low congestion
  - 31-60: Moderate congestion
  - 61-80: High congestion
  - 81-100: Severe congestion
- `cached`: Whether the result was retrieved from cache
- `predicted_at`: Timestamp when the prediction was made

**Status Codes:**
- `200 OK` - Prediction successful
- `400 Bad Request` - Invalid input
- `500 Internal Server Error` - Server error

**Examples:**

```bash
# Basic prediction
curl -X POST http://localhost:8080/predict-traffic \
  -H "Content-Type: application/json" \
  -d '{
    "intersection_id": "A1",
    "timestamp": "2025-10-26T18:00:00Z",
    "vehicles": 75
  }'

# Morning rush hour
curl -X POST http://localhost:8080/predict-traffic \
  -H "Content-Type: application/json" \
  -d '{
    "intersection_id": "B2",
    "timestamp": "2025-10-26T08:30:00Z",
    "vehicles": 120
  }'

# Night time low traffic
curl -X POST http://localhost:8080/predict-traffic \
  -H "Content-Type: application/json" \
  -d '{
    "intersection_id": "C3",
    "timestamp": "2025-10-26T02:00:00Z",
    "vehicles": 10
  }'
```

**Error Responses:**

```json
{
  "error": "Validation failed",
  "message": "intersection_id is required",
  "code": 400
}
```

---

### 3. Traffic History

Retrieve historical traffic predictions with pagination.

**Endpoint:** `GET /traffic-history`

**Query Parameters:**
- `intersection_id` (string, optional): Filter by intersection ID
- `page` (integer, optional, default: 1): Page number (must be >= 1)
- `limit` (integer, optional, default: 10): Results per page (1-100)

**Response:**
```json
{
  "data": [
    {
      "id": 123,
      "intersection_id": "A1",
      "input_data": {...},
      "score": 75.5,
      "vehicles": 50,
      "timestamp": "2025-10-26T18:00:00Z",
      "created_at": "2025-10-26T18:00:01Z"
    }
  ],
  "page": 1,
  "limit": 10,
  "count": 10
}
```

**Status Codes:**
- `200 OK` - Request successful
- `500 Internal Server Error` - Server error

**Examples:**

```bash
# Get all history (first page)
curl "http://localhost:8080/traffic-history"

# Filter by intersection
curl "http://localhost:8080/traffic-history?intersection_id=A1"

# Pagination
curl "http://localhost:8080/traffic-history?page=2&limit=20"

# Combined filters
curl "http://localhost:8080/traffic-history?intersection_id=A1&page=1&limit=50"
```

---

### 4. City-Wide Statistics

Get aggregated congestion statistics for the entire city.

**Endpoint:** `GET /stats`

**Query Parameters:**
- `hours` (integer, optional, default: 24): Time window in hours

**Response:**
```json
{
  "avg_score": 65.5,
  "max_score": 95.0,
  "min_score": 20.0,
  "total_predictions": 1500,
  "hours": 24,
  "hourly_breakdown": [
    {
      "hour": 8,
      "avg_score": 82.3,
      "count": 45
    },
    {
      "hour": 17,
      "avg_score": 91.2,
      "count": 67
    }
  ]
}
```

**Response Fields:**
- `avg_score`: Average congestion score across all predictions
- `max_score`: Maximum congestion score observed
- `min_score`: Minimum congestion score observed
- `total_predictions`: Total number of predictions in the time window
- `hours`: Time window used for statistics
- `hourly_breakdown`: Array of hourly statistics

**Status Codes:**
- `200 OK` - Request successful
- `500 Internal Server Error` - Server error

**Examples:**

```bash
# Last 24 hours (default)
curl "http://localhost:8080/stats"

# Last 12 hours
curl "http://localhost:8080/stats?hours=12"

# Last week
curl "http://localhost:8080/stats?hours=168"
```

---

### 5. Prometheus Metrics

Prometheus-compatible metrics endpoint for monitoring.

**Endpoint:** `GET /metrics`

**Response:** Prometheus text format

**Metrics Available:**
- `traffic_api_requests_total` - Total HTTP requests (counter)
- `traffic_api_request_duration_seconds` - Request duration (histogram)
- `traffic_api_response_size_bytes` - Response size (histogram)
- `traffic_api_cache_hits_total` - Cache hits (counter)
- `traffic_api_cache_misses_total` - Cache misses (counter)
- `traffic_api_predictions_total` - Total predictions (counter)

**Example:**
```bash
curl http://localhost:8080/metrics
```

---

## Error Handling

All errors follow a consistent format:

```json
{
  "error": "Error type",
  "message": "Detailed error message",
  "code": 400
}
```

### Common Error Codes

- `400 Bad Request` - Invalid input or validation error
- `404 Not Found` - Endpoint not found
- `500 Internal Server Error` - Server-side error
- `503 Service Unavailable` - Service degraded (database or cache unavailable)

---

## Rate Limiting

Currently, there is no rate limiting implemented. In production, consider implementing rate limiting to prevent abuse.

---

## Caching

Predictions are cached in Redis with a 10-minute TTL. Identical requests within the cache window will return cached results (indicated by `"cached": true` in the response).

Cache key is generated from:
- Intersection ID
- Timestamp
- Vehicle count

---

## Best Practices

1. **Use RFC3339 timestamps**: Always use ISO 8601 format (e.g., `2025-10-26T18:00:00Z`)
2. **Handle errors gracefully**: Check status codes and parse error responses
3. **Implement retries**: For 5xx errors, implement exponential backoff
4. **Monitor cache hit rate**: Use the `/metrics` endpoint to monitor cache effectiveness
5. **Batch requests**: For multiple predictions, consider implementing batch processing

---

## Example Integration

### Python Example

```python
import requests
from datetime import datetime

def predict_traffic(intersection_id, vehicles):
    url = "http://localhost:8080/predict-traffic"
    payload = {
        "intersection_id": intersection_id,
        "timestamp": datetime.utcnow().isoformat() + "Z",
        "vehicles": vehicles
    }
    
    response = requests.post(url, json=payload)
    
    if response.status_code == 200:
        data = response.json()
        print(f"Congestion score: {data['score']}")
        print(f"Cached: {data['cached']}")
        return data
    else:
        print(f"Error: {response.json()}")
        return None

# Usage
predict_traffic("A1", 75)
```

### JavaScript Example

```javascript
async function predictTraffic(intersectionId, vehicles) {
  const response = await fetch('http://localhost:8080/predict-traffic', {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({
      intersection_id: intersectionId,
      timestamp: new Date().toISOString(),
      vehicles: vehicles,
    }),
  });

  if (response.ok) {
    const data = await response.json();
    console.log(`Congestion score: ${data.score}`);
    return data;
  } else {
    const error = await response.json();
    console.error('Error:', error);
    return null;
  }
}

// Usage
predictTraffic('A1', 75);
```

---

## Support

For issues or questions, please open an issue on GitHub.

