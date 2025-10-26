-- Database initialization script for Traffic Flow Predictor

-- Create traffic_predictions table
CREATE TABLE IF NOT EXISTS traffic_predictions (
    id SERIAL PRIMARY KEY,
    intersection_id VARCHAR(100) NOT NULL,
    input_data JSONB NOT NULL,
    score FLOAT NOT NULL,
    vehicles INT NOT NULL,
    timestamp TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create indexes for better query performance
CREATE INDEX IF NOT EXISTS idx_intersection_id ON traffic_predictions(intersection_id);
CREATE INDEX IF NOT EXISTS idx_timestamp ON traffic_predictions(timestamp);
CREATE INDEX IF NOT EXISTS idx_created_at ON traffic_predictions(created_at);
CREATE INDEX IF NOT EXISTS idx_score ON traffic_predictions(score);

-- Create a composite index for common queries
CREATE INDEX IF NOT EXISTS idx_intersection_created ON traffic_predictions(intersection_id, created_at DESC);

-- Insert some sample data for testing
INSERT INTO traffic_predictions (intersection_id, input_data, score, vehicles, timestamp, created_at)
VALUES 
    ('A1', '{"intersection_id": "A1", "timestamp": "2025-10-26T08:00:00Z", "vehicles": 45}', 65.5, 45, '2025-10-26 08:00:00', NOW()),
    ('A1', '{"intersection_id": "A1", "timestamp": "2025-10-26T09:00:00Z", "vehicles": 78}', 82.3, 78, '2025-10-26 09:00:00', NOW()),
    ('B2', '{"intersection_id": "B2", "timestamp": "2025-10-26T08:00:00Z", "vehicles": 32}', 48.7, 32, '2025-10-26 08:00:00', NOW()),
    ('B2', '{"intersection_id": "B2", "timestamp": "2025-10-26T17:00:00Z", "vehicles": 95}', 91.2, 95, '2025-10-26 17:00:00', NOW()),
    ('C3', '{"intersection_id": "C3", "timestamp": "2025-10-26T12:00:00Z", "vehicles": 55}', 58.9, 55, '2025-10-26 12:00:00', NOW())
ON CONFLICT DO NOTHING;

-- Create a view for recent high congestion areas
CREATE OR REPLACE VIEW high_congestion_areas AS
SELECT 
    intersection_id,
    AVG(score) as avg_score,
    MAX(score) as max_score,
    COUNT(*) as prediction_count
FROM traffic_predictions
WHERE created_at >= NOW() - INTERVAL '24 hours'
GROUP BY intersection_id
HAVING AVG(score) > 70
ORDER BY avg_score DESC;

-- Grant permissions (if needed)
GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA public TO user;
GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA public TO user;

