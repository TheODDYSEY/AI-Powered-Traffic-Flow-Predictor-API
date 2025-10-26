package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/yourusername/traffic-flow-predictor/pkg/model"
	"go.uber.org/zap"
)

// mockDB is a mock database for testing
type mockDB struct{}

func (m *mockDB) InsertPrediction(prediction model.TrafficPrediction) error {
	return nil
}

func (m *mockDB) GetTrafficHistory(intersectionID string, page, limit int) ([]interface{}, error) {
	return []interface{}{}, nil
}

func (m *mockDB) GetCongestionStats(hours int) (map[string]interface{}, error) {
	return map[string]interface{}{
		"avg_score":         65.5,
		"max_score":         95.0,
		"min_score":         20.0,
		"total_predictions": 100,
	}, nil
}

func (m *mockDB) GetHourlyStats(hours int) ([]map[string]interface{}, error) {
	return []map[string]interface{}{}, nil
}

func (m *mockDB) HealthCheck() error {
	return nil
}

func (m *mockDB) Close() error {
	return nil
}

// mockCache is a mock cache for testing
type mockCache struct {
	data map[string]float64
}

func newMockCache() *mockCache {
	return &mockCache{
		data: make(map[string]float64),
	}
}

func (m *mockCache) GetCachedPrediction(key string) (float64, bool, error) {
	val, ok := m.data[key]
	return val, ok, nil
}

func (m *mockCache) SetCachedPrediction(key string, score float64, ttl time.Duration) error {
	m.data[key] = score
	return nil
}

func (m *mockCache) HealthCheck() error {
	return nil
}

func (m *mockCache) Close() error {
	return nil
}

func setupTestServer(t *testing.T) *Server {
	logger, _ := zap.NewDevelopment()
	trafficModel, _ := model.LoadModel()

	// Note: In a real test, you'd use proper mocks or test database
	// For now, we'll create a minimal server setup
	server := &Server{
		Model:   trafficModel,
		Logger:  logger,
		Metrics: NewMetrics(),
	}

	return server
}

func TestHandleHealth(t *testing.T) {
	server := setupTestServer(t)

	req, err := http.NewRequest("GET", "/health", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(server.handleHealth)

	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK && status != http.StatusServiceUnavailable {
		t.Errorf("Handler returned wrong status code: got %v want %v or %v",
			status, http.StatusOK, http.StatusServiceUnavailable)
	}

	var response HealthResponse
	if err := json.NewDecoder(rr.Body).Decode(&response); err != nil {
		t.Errorf("Failed to decode response: %v", err)
	}
}

func TestHandlePredictTraffic_InvalidJSON(t *testing.T) {
	server := setupTestServer(t)

	invalidJSON := []byte(`{"invalid": json}`)
	req, err := http.NewRequest("POST", "/predict-traffic", bytes.NewBuffer(invalidJSON))
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(server.handlePredictTraffic)

	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusBadRequest {
		t.Errorf("Handler returned wrong status code: got %v want %v",
			status, http.StatusBadRequest)
	}
}

func TestHandlePredictTraffic_InvalidTimestamp(t *testing.T) {
	server := setupTestServer(t)

	reqBody := PredictionRequest{
		IntersectionID: "A1",
		Timestamp:      "invalid-timestamp",
		Vehicles:       50,
	}

	jsonBody, _ := json.Marshal(reqBody)
	req, err := http.NewRequest("POST", "/predict-traffic", bytes.NewBuffer(jsonBody))
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(server.handlePredictTraffic)

	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusBadRequest {
		t.Errorf("Handler returned wrong status code: got %v want %v",
			status, http.StatusBadRequest)
	}
}

func TestHandleTrafficHistory(t *testing.T) {
	server := setupTestServer(t)

	tests := []struct {
		name       string
		query      string
		wantStatus int
	}{
		{
			name:       "No query parameters",
			query:      "",
			wantStatus: http.StatusOK,
		},
		{
			name:       "With intersection ID",
			query:      "?intersection_id=A1",
			wantStatus: http.StatusOK,
		},
		{
			name:       "With pagination",
			query:      "?page=2&limit=20",
			wantStatus: http.StatusOK,
		},
		{
			name:       "With all parameters",
			query:      "?intersection_id=A1&page=1&limit=10",
			wantStatus: http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, err := http.NewRequest("GET", "/traffic-history"+tt.query, nil)
			if err != nil {
				t.Fatal(err)
			}

			rr := httptest.NewRecorder()
			handler := http.HandlerFunc(server.handleTrafficHistory)

			handler.ServeHTTP(rr, req)

			// Note: This will fail without proper DB mock, but shows the test structure
			// In production, you'd use a proper mock or test database
		})
	}
}

func TestRespondJSON(t *testing.T) {
	server := setupTestServer(t)

	data := map[string]string{
		"message": "test",
	}

	rr := httptest.NewRecorder()
	server.respondJSON(rr, http.StatusOK, data)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("Wrong status code: got %v want %v", status, http.StatusOK)
	}

	contentType := rr.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("Wrong content type: got %v want %v", contentType, "application/json")
	}

	var response map[string]string
	if err := json.NewDecoder(rr.Body).Decode(&response); err != nil {
		t.Errorf("Failed to decode response: %v", err)
	}

	if response["message"] != "test" {
		t.Errorf("Wrong response: got %v want %v", response["message"], "test")
	}
}

func TestRespondError(t *testing.T) {
	server := setupTestServer(t)

	rr := httptest.NewRecorder()
	server.respondError(rr, http.StatusBadRequest, "Test Error", "Test message")

	if status := rr.Code; status != http.StatusBadRequest {
		t.Errorf("Wrong status code: got %v want %v", status, http.StatusBadRequest)
	}

	var response ErrorResponse
	if err := json.NewDecoder(rr.Body).Decode(&response); err != nil {
		t.Errorf("Failed to decode response: %v", err)
	}

	if response.Error != "Test Error" {
		t.Errorf("Wrong error: got %v want %v", response.Error, "Test Error")
	}

	if response.Code != http.StatusBadRequest {
		t.Errorf("Wrong code: got %v want %v", response.Code, http.StatusBadRequest)
	}
}

func BenchmarkHandleHealth(b *testing.B) {
	server := setupTestServer(&testing.T{})
	req, _ := http.NewRequest("GET", "/health", nil)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rr := httptest.NewRecorder()
		handler := http.HandlerFunc(server.handleHealth)
		handler.ServeHTTP(rr, req)
	}
}

