package model

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math"
	"time"
)

// TrafficInput represents the input data for traffic prediction
type TrafficInput struct {
	IntersectionID string    `json:"intersection_id"`
	Timestamp      time.Time `json:"timestamp"`
	Vehicles       int       `json:"vehicles"`
}

// TrafficPrediction represents the output of a traffic prediction
type TrafficPrediction struct {
	IntersectionID string    `json:"intersection_id"`
	Timestamp      time.Time `json:"timestamp"`
	Vehicles       int       `json:"vehicles"`
	Score          float64   `json:"score"`
	PredictedAt    time.Time `json:"predicted_at"`
}

// TrafficModel represents the ML model for traffic prediction
type TrafficModel struct {
	// Weights for different factors affecting traffic
	HourWeights    map[int]float64
	VehicleWeight  float64
	BaselineScore  float64
	WeekdayWeights map[time.Weekday]float64
}

// LoadModel initializes and returns a new TrafficModel with predefined weights
func LoadModel() (*TrafficModel, error) {
	// Simulated time-series regression model with hardcoded weights
	// In production, these would be loaded from a trained model file
	
	hourWeights := make(map[int]float64)
	// Peak hours (7-9 AM, 5-7 PM) have higher weights
	for hour := 0; hour < 24; hour++ {
		switch {
		case hour >= 7 && hour <= 9:
			hourWeights[hour] = 1.8 // Morning rush
		case hour >= 17 && hour <= 19:
			hourWeights[hour] = 2.0 // Evening rush (highest)
		case hour >= 12 && hour <= 14:
			hourWeights[hour] = 1.3 // Lunch time
		case hour >= 22 || hour <= 5:
			hourWeights[hour] = 0.3 // Night time (lowest)
		default:
			hourWeights[hour] = 1.0 // Normal hours
		}
	}

	weekdayWeights := map[time.Weekday]float64{
		time.Monday:    1.2,
		time.Tuesday:   1.3,
		time.Wednesday: 1.3,
		time.Thursday:  1.3,
		time.Friday:    1.5, // Highest weekday traffic
		time.Saturday:  0.8,
		time.Sunday:    0.6, // Lowest traffic
	}

	return &TrafficModel{
		HourWeights:    hourWeights,
		VehicleWeight:  0.5,
		BaselineScore:  20.0,
		WeekdayWeights: weekdayWeights,
	}, nil
}

// Predict calculates the congestion score (0-100) based on input data
func (m *TrafficModel) Predict(input TrafficInput) (float64, error) {
	if input.Vehicles < 0 {
		return 0, fmt.Errorf("vehicles count cannot be negative")
	}

	hour := input.Timestamp.Hour()
	weekday := input.Timestamp.Weekday()

	// Get weights
	hourWeight, ok := m.HourWeights[hour]
	if !ok {
		hourWeight = 1.0
	}

	weekdayWeight, ok := m.WeekdayWeights[weekday]
	if !ok {
		weekdayWeight = 1.0
	}

	// Calculate congestion score using weighted formula
	// score = baseline + (vehicles * vehicle_weight * hour_weight * weekday_weight)
	rawScore := m.BaselineScore + (float64(input.Vehicles) * m.VehicleWeight * hourWeight * weekdayWeight)

	// Apply sigmoid-like normalization to keep score between 0-100
	normalizedScore := 100 * (1 - math.Exp(-rawScore/50))

	// Clamp between 0 and 100
	score := math.Max(0, math.Min(100, normalizedScore))

	return score, nil
}

// GenerateInputHash creates a unique hash for caching purposes
func GenerateInputHash(input TrafficInput) string {
	// Create a deterministic string representation
	data := fmt.Sprintf("%s|%s|%d",
		input.IntersectionID,
		input.Timestamp.Format(time.RFC3339),
		input.Vehicles,
	)

	hash := sha256.Sum256([]byte(data))
	return fmt.Sprintf("%x", hash)
}

// ValidateInput validates the traffic input data
func ValidateInput(input TrafficInput) error {
	if input.IntersectionID == "" {
		return fmt.Errorf("intersection_id is required")
	}

	if input.Timestamp.IsZero() {
		return fmt.Errorf("timestamp is required")
	}

	if input.Vehicles < 0 {
		return fmt.Errorf("vehicles count must be non-negative")
	}

	// Check if timestamp is not too far in the future (more than 24 hours)
	if input.Timestamp.After(time.Now().Add(24 * time.Hour)) {
		return fmt.Errorf("timestamp cannot be more than 24 hours in the future")
	}

	return nil
}

// MarshalInput converts TrafficInput to JSON bytes for storage
func MarshalInput(input TrafficInput) ([]byte, error) {
	return json.Marshal(input)
}

// UnmarshalInput converts JSON bytes to TrafficInput
func UnmarshalInput(data []byte) (*TrafficInput, error) {
	var input TrafficInput
	err := json.Unmarshal(data, &input)
	if err != nil {
		return nil, err
	}
	return &input, nil
}

