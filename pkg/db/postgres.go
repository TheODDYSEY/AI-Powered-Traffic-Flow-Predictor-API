package db

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	_ "github.com/lib/pq"
	"github.com/yourusername/traffic-flow-predictor/pkg/model"
)

// PostgresDB wraps the database connection
type PostgresDB struct {
	DB *sql.DB
}

// TrafficRecord represents a database record
type TrafficRecord struct {
	ID             int64
	IntersectionID string
	InputData      json.RawMessage
	Score          float64
	Vehicles       int
	Timestamp      time.Time
	CreatedAt      time.Time
}

// ConnectDB establishes a connection to PostgreSQL
func ConnectDB(dsn string) (*PostgresDB, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Test the connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	// Set connection pool settings
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	return &PostgresDB{DB: db}, nil
}

// Close closes the database connection
func (p *PostgresDB) Close() error {
	return p.DB.Close()
}

// RunMigrations creates the necessary database tables
func (p *PostgresDB) RunMigrations() error {
	// Create table
	createTableQuery := `
	CREATE TABLE IF NOT EXISTS traffic_predictions (
		id SERIAL PRIMARY KEY,
		intersection_id VARCHAR(100) NOT NULL,
		input_data JSONB NOT NULL,
		score FLOAT NOT NULL,
		vehicles INT NOT NULL,
		timestamp TIMESTAMP NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);
	`

	_, err := p.DB.Exec(createTableQuery)
	if err != nil {
		return fmt.Errorf("failed to create table: %w", err)
	}

	// Create indexes
	indexes := []string{
		`CREATE INDEX IF NOT EXISTS idx_intersection_id ON traffic_predictions(intersection_id);`,
		`CREATE INDEX IF NOT EXISTS idx_timestamp ON traffic_predictions(timestamp);`,
		`CREATE INDEX IF NOT EXISTS idx_created_at ON traffic_predictions(created_at);`,
	}

	for _, indexQuery := range indexes {
		_, err := p.DB.Exec(indexQuery)
		if err != nil {
			return fmt.Errorf("failed to create index: %w", err)
		}
	}

	return nil
}

// InsertPrediction stores a traffic prediction in the database
func (p *PostgresDB) InsertPrediction(prediction model.TrafficPrediction) error {
	inputData, err := json.Marshal(map[string]interface{}{
		"intersection_id": prediction.IntersectionID,
		"timestamp":       prediction.Timestamp,
		"vehicles":        prediction.Vehicles,
	})
	if err != nil {
		return fmt.Errorf("failed to marshal input data: %w", err)
	}

	query := `
		INSERT INTO traffic_predictions (intersection_id, input_data, score, vehicles, timestamp, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	_, err = p.DB.Exec(query,
		prediction.IntersectionID,
		inputData,
		prediction.Score,
		prediction.Vehicles,
		prediction.Timestamp,
		prediction.PredictedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to insert prediction: %w", err)
	}

	return nil
}

// GetTrafficHistory retrieves paginated historical predictions
func (p *PostgresDB) GetTrafficHistory(intersectionID string, page, limit int) ([]TrafficRecord, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	offset := (page - 1) * limit

	var query string
	var args []interface{}

	if intersectionID != "" {
		query = `
			SELECT id, intersection_id, input_data, score, vehicles, timestamp, created_at
			FROM traffic_predictions
			WHERE intersection_id = $1
			ORDER BY created_at DESC
			LIMIT $2 OFFSET $3
		`
		args = []interface{}{intersectionID, limit, offset}
	} else {
		query = `
			SELECT id, intersection_id, input_data, score, vehicles, timestamp, created_at
			FROM traffic_predictions
			ORDER BY created_at DESC
			LIMIT $1 OFFSET $2
		`
		args = []interface{}{limit, offset}
	}

	rows, err := p.DB.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query traffic history: %w", err)
	}
	defer rows.Close()

	var records []TrafficRecord
	for rows.Next() {
		var record TrafficRecord
		err := rows.Scan(
			&record.ID,
			&record.IntersectionID,
			&record.InputData,
			&record.Score,
			&record.Vehicles,
			&record.Timestamp,
			&record.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}
		records = append(records, record)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rows: %w", err)
	}

	return records, nil
}

// GetCongestionStats retrieves city-wide congestion statistics
func (p *PostgresDB) GetCongestionStats(hours int) (map[string]interface{}, error) {
	if hours < 1 {
		hours = 24
	}

	query := `
		SELECT 
			AVG(score) as avg_score,
			MAX(score) as max_score,
			MIN(score) as min_score,
			COUNT(*) as total_predictions
		FROM traffic_predictions
		WHERE created_at >= NOW() - INTERVAL '1 hour' * $1
	`

	var avgScore, maxScore, minScore sql.NullFloat64
	var totalPredictions int

	err := p.DB.QueryRow(query, hours).Scan(&avgScore, &maxScore, &minScore, &totalPredictions)
	if err != nil {
		return nil, fmt.Errorf("failed to get congestion stats: %w", err)
	}

	stats := map[string]interface{}{
		"avg_score":         0.0,
		"max_score":         0.0,
		"min_score":         0.0,
		"total_predictions": totalPredictions,
		"hours":             hours,
	}

	if avgScore.Valid {
		stats["avg_score"] = avgScore.Float64
	}
	if maxScore.Valid {
		stats["max_score"] = maxScore.Float64
	}
	if minScore.Valid {
		stats["min_score"] = minScore.Float64
	}

	return stats, nil
}

// GetHourlyStats retrieves average congestion score per hour
func (p *PostgresDB) GetHourlyStats(hours int) ([]map[string]interface{}, error) {
	if hours < 1 {
		hours = 24
	}

	query := `
		SELECT 
			EXTRACT(HOUR FROM timestamp) as hour,
			AVG(score) as avg_score,
			COUNT(*) as count
		FROM traffic_predictions
		WHERE created_at >= NOW() - INTERVAL '1 hour' * $1
		GROUP BY EXTRACT(HOUR FROM timestamp)
		ORDER BY hour
	`

	rows, err := p.DB.Query(query, hours)
	if err != nil {
		return nil, fmt.Errorf("failed to get hourly stats: %w", err)
	}
	defer rows.Close()

	var stats []map[string]interface{}
	for rows.Next() {
		var hour int
		var avgScore float64
		var count int

		err := rows.Scan(&hour, &avgScore, &count)
		if err != nil {
			return nil, fmt.Errorf("failed to scan hourly stats: %w", err)
		}

		stats = append(stats, map[string]interface{}{
			"hour":      hour,
			"avg_score": avgScore,
			"count":     count,
		})
	}

	return stats, nil
}

// HealthCheck verifies database connectivity
func (p *PostgresDB) HealthCheck() error {
	return p.DB.Ping()
}
