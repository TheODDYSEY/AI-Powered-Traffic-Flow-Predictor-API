package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gorilla/mux"
	"github.com/yourusername/traffic-flow-predictor/pkg/cache"
	"github.com/yourusername/traffic-flow-predictor/pkg/db"
	"github.com/yourusername/traffic-flow-predictor/pkg/model"
	"go.uber.org/zap"
)

// Server represents the API server
type Server struct {
	Router       *mux.Router
	DB           *db.PostgresDB
	Cache        *cache.RedisCache
	Model        *model.TrafficModel
	Logger       *zap.Logger
	WorkerPool   chan model.TrafficInput
	WorkerCount  int
	Metrics      *Metrics
	wg           sync.WaitGroup
	shutdownChan chan struct{}
}

// PredictionRequest represents the request body for prediction
type PredictionRequest struct {
	IntersectionID string `json:"intersection_id"`
	Timestamp      string `json:"timestamp"`
	Vehicles       int    `json:"vehicles"`
}

// PredictionResponse represents the response for prediction
type PredictionResponse struct {
	IntersectionID string    `json:"intersection_id"`
	Timestamp      time.Time `json:"timestamp"`
	Vehicles       int       `json:"vehicles"`
	Score          float64   `json:"score"`
	Cached         bool      `json:"cached"`
	PredictedAt    time.Time `json:"predicted_at"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
	Code    int    `json:"code"`
}

// HealthResponse represents the health check response
type HealthResponse struct {
	Status   string                 `json:"status"`
	Database string                 `json:"database"`
	Cache    string                 `json:"cache"`
	Uptime   string                 `json:"uptime"`
	Details  map[string]interface{} `json:"details,omitempty"`
}

// NewServer creates a new API server
func NewServer(database *db.PostgresDB, redisCache *cache.RedisCache, trafficModel *model.TrafficModel, logger *zap.Logger) *Server {
	server := &Server{
		Router:       mux.NewRouter(),
		DB:           database,
		Cache:        redisCache,
		Model:        trafficModel,
		Logger:       logger,
		WorkerCount:  10,
		WorkerPool:   make(chan model.TrafficInput, 100),
		Metrics:      NewMetrics(),
		shutdownChan: make(chan struct{}),
	}

	server.setupRoutes()
	server.startWorkers()

	return server
}

// setupRoutes configures all API routes
func (s *Server) setupRoutes() {
	// Middleware
	s.Router.Use(s.loggingMiddleware)
	s.Router.Use(s.metricsMiddleware)

	// Routes
	s.Router.HandleFunc("/health", s.handleHealth).Methods("GET")
	s.Router.HandleFunc("/predict-traffic", s.handlePredictTraffic).Methods("POST")
	s.Router.HandleFunc("/traffic-history", s.handleTrafficHistory).Methods("GET")
	s.Router.HandleFunc("/stats", s.handleStats).Methods("GET")
	s.Router.Handle("/metrics", s.Metrics.Handler()).Methods("GET")
}

// startWorkers initializes the goroutine pool for concurrent predictions
func (s *Server) startWorkers() {
	for i := 0; i < s.WorkerCount; i++ {
		s.wg.Add(1)
		go s.worker(i)
	}
}

// worker processes traffic predictions from the worker pool
func (s *Server) worker(id int) {
	defer s.wg.Done()

	s.Logger.Info("Worker started", zap.Int("worker_id", id))

	for {
		select {
		case input := <-s.WorkerPool:
			s.Logger.Debug("Worker processing input",
				zap.Int("worker_id", id),
				zap.String("intersection_id", input.IntersectionID),
			)

			// Process the prediction
			score, err := s.Model.Predict(input)
			if err != nil {
				s.Logger.Error("Prediction failed",
					zap.Int("worker_id", id),
					zap.Error(err),
				)
				continue
			}

			// Store in database
			prediction := model.TrafficPrediction{
				IntersectionID: input.IntersectionID,
				Timestamp:      input.Timestamp,
				Vehicles:       input.Vehicles,
				Score:          score,
				PredictedAt:    time.Now(),
			}

			if err := s.DB.InsertPrediction(prediction); err != nil {
				s.Logger.Error("Failed to store prediction",
					zap.Int("worker_id", id),
					zap.Error(err),
				)
			}

		case <-s.shutdownChan:
			s.Logger.Info("Worker shutting down", zap.Int("worker_id", id))
			return
		}
	}
}

// handleHealth handles the health check endpoint
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	response := HealthResponse{
		Status: "OK",
	}

	// Check database
	if err := s.DB.HealthCheck(); err != nil {
		response.Database = "unhealthy"
		response.Status = "degraded"
	} else {
		response.Database = "healthy"
	}

	// Check cache
	if err := s.Cache.HealthCheck(); err != nil {
		response.Cache = "unhealthy"
		response.Status = "degraded"
	} else {
		response.Cache = "healthy"
	}

	statusCode := http.StatusOK
	if response.Status == "degraded" {
		statusCode = http.StatusServiceUnavailable
	}

	s.respondJSON(w, statusCode, response)
}

// handlePredictTraffic handles traffic prediction requests
func (s *Server) handlePredictTraffic(w http.ResponseWriter, r *http.Request) {
	var req PredictionRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.respondError(w, http.StatusBadRequest, "Invalid JSON", err.Error())
		return
	}

	// Parse timestamp
	timestamp, err := time.Parse(time.RFC3339, req.Timestamp)
	if err != nil {
		s.respondError(w, http.StatusBadRequest, "Invalid timestamp format", "Use RFC3339 format")
		return
	}

	input := model.TrafficInput{
		IntersectionID: req.IntersectionID,
		Timestamp:      timestamp,
		Vehicles:       req.Vehicles,
	}

	// Validate input
	if err := model.ValidateInput(input); err != nil {
		s.respondError(w, http.StatusBadRequest, "Validation failed", err.Error())
		return
	}

	// Generate cache key
	cacheKey := model.GenerateInputHash(input)

	// Check cache first
	cachedScore, found, err := s.Cache.GetCachedPrediction(cacheKey)
	if err != nil {
		s.Logger.Warn("Cache lookup failed", zap.Error(err))
	}

	if found {
		s.Metrics.CacheHits.Inc()
		response := PredictionResponse{
			IntersectionID: input.IntersectionID,
			Timestamp:      input.Timestamp,
			Vehicles:       input.Vehicles,
			Score:          cachedScore,
			Cached:         true,
			PredictedAt:    time.Now(),
		}
		s.respondJSON(w, http.StatusOK, response)
		return
	}

	s.Metrics.CacheMisses.Inc()

	// Predict
	score, err := s.Model.Predict(input)
	if err != nil {
		s.respondError(w, http.StatusInternalServerError, "Prediction failed", err.Error())
		return
	}

	// Cache the result (TTL: 10 minutes)
	if err := s.Cache.SetCachedPrediction(cacheKey, score, 10*time.Minute); err != nil {
		s.Logger.Warn("Failed to cache prediction", zap.Error(err))
	}

	// Store in database asynchronously
	prediction := model.TrafficPrediction{
		IntersectionID: input.IntersectionID,
		Timestamp:      input.Timestamp,
		Vehicles:       input.Vehicles,
		Score:          score,
		PredictedAt:    time.Now(),
	}

	go func() {
		if err := s.DB.InsertPrediction(prediction); err != nil {
			s.Logger.Error("Failed to store prediction", zap.Error(err))
		}
	}()

	response := PredictionResponse{
		IntersectionID: input.IntersectionID,
		Timestamp:      input.Timestamp,
		Vehicles:       input.Vehicles,
		Score:          score,
		Cached:         false,
		PredictedAt:    time.Now(),
	}

	s.respondJSON(w, http.StatusOK, response)
}

// handleTrafficHistory handles historical traffic data requests
func (s *Server) handleTrafficHistory(w http.ResponseWriter, r *http.Request) {
	intersectionID := r.URL.Query().Get("intersection_id")
	pageStr := r.URL.Query().Get("page")
	limitStr := r.URL.Query().Get("limit")

	page := 1
	limit := 10

	if pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}

	records, err := s.DB.GetTrafficHistory(intersectionID, page, limit)
	if err != nil {
		s.respondError(w, http.StatusInternalServerError, "Failed to fetch history", err.Error())
		return
	}

	response := map[string]interface{}{
		"data":  records,
		"page":  page,
		"limit": limit,
		"count": len(records),
	}

	s.respondJSON(w, http.StatusOK, response)
}

// handleStats handles city-wide statistics requests
func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	hoursStr := r.URL.Query().Get("hours")
	hours := 24

	if hoursStr != "" {
		if h, err := strconv.Atoi(hoursStr); err == nil && h > 0 {
			hours = h
		}
	}

	stats, err := s.DB.GetCongestionStats(hours)
	if err != nil {
		s.respondError(w, http.StatusInternalServerError, "Failed to fetch stats", err.Error())
		return
	}

	hourlyStats, err := s.DB.GetHourlyStats(hours)
	if err != nil {
		s.Logger.Warn("Failed to fetch hourly stats", zap.Error(err))
	} else {
		stats["hourly_breakdown"] = hourlyStats
	}

	s.respondJSON(w, http.StatusOK, stats)
}

// respondJSON sends a JSON response
func (s *Server) respondJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}

// respondError sends an error response
func (s *Server) respondError(w http.ResponseWriter, statusCode int, error string, message string) {
	response := ErrorResponse{
		Error:   error,
		Message: message,
		Code:    statusCode,
	}
	s.respondJSON(w, statusCode, response)
}

// Shutdown gracefully shuts down the server
func (s *Server) Shutdown() {
	s.Logger.Info("Shutting down server...")
	close(s.shutdownChan)
	s.wg.Wait()
	s.Logger.Info("All workers stopped")
}
