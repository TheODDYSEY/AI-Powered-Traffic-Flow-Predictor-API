package model

import (
	"testing"
	"time"
)

func TestLoadModel(t *testing.T) {
	model, err := LoadModel()
	if err != nil {
		t.Fatalf("Failed to load model: %v", err)
	}

	if model == nil {
		t.Fatal("Model is nil")
	}

	if len(model.HourWeights) != 24 {
		t.Errorf("Expected 24 hour weights, got %d", len(model.HourWeights))
	}

	if len(model.WeekdayWeights) != 7 {
		t.Errorf("Expected 7 weekday weights, got %d", len(model.WeekdayWeights))
	}
}

func TestPredict(t *testing.T) {
	model, err := LoadModel()
	if err != nil {
		t.Fatalf("Failed to load model: %v", err)
	}

	tests := []struct {
		name     string
		input    TrafficInput
		wantErr  bool
		minScore float64
		maxScore float64
	}{
		{
			name: "Morning rush hour",
			input: TrafficInput{
				IntersectionID: "A1",
				Timestamp:      time.Date(2025, 10, 26, 8, 0, 0, 0, time.UTC),
				Vehicles:       50,
			},
			wantErr:  false,
			minScore: 0,
			maxScore: 100,
		},
		{
			name: "Evening rush hour",
			input: TrafficInput{
				IntersectionID: "B2",
				Timestamp:      time.Date(2025, 10, 26, 18, 0, 0, 0, time.UTC),
				Vehicles:       100,
			},
			wantErr:  false,
			minScore: 0,
			maxScore: 100,
		},
		{
			name: "Night time low traffic",
			input: TrafficInput{
				IntersectionID: "C3",
				Timestamp:      time.Date(2025, 10, 26, 2, 0, 0, 0, time.UTC),
				Vehicles:       5,
			},
			wantErr:  false,
			minScore: 0,
			maxScore: 100,
		},
		{
			name: "Negative vehicles",
			input: TrafficInput{
				IntersectionID: "D4",
				Timestamp:      time.Date(2025, 10, 26, 12, 0, 0, 0, time.UTC),
				Vehicles:       -10,
			},
			wantErr: true,
		},
		{
			name: "Zero vehicles",
			input: TrafficInput{
				IntersectionID: "E5",
				Timestamp:      time.Date(2025, 10, 26, 12, 0, 0, 0, time.UTC),
				Vehicles:       0,
			},
			wantErr:  false,
			minScore: 0,
			maxScore: 100,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			score, err := model.Predict(tt.input)

			if tt.wantErr {
				if err == nil {
					t.Error("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}

			if score < tt.minScore || score > tt.maxScore {
				t.Errorf("Score %f is out of range [%f, %f]", score, tt.minScore, tt.maxScore)
			}
		})
	}
}

func TestValidateInput(t *testing.T) {
	tests := []struct {
		name    string
		input   TrafficInput
		wantErr bool
	}{
		{
			name: "Valid input",
			input: TrafficInput{
				IntersectionID: "A1",
				Timestamp:      time.Now(),
				Vehicles:       50,
			},
			wantErr: false,
		},
		{
			name: "Empty intersection ID",
			input: TrafficInput{
				IntersectionID: "",
				Timestamp:      time.Now(),
				Vehicles:       50,
			},
			wantErr: true,
		},
		{
			name: "Zero timestamp",
			input: TrafficInput{
				IntersectionID: "A1",
				Timestamp:      time.Time{},
				Vehicles:       50,
			},
			wantErr: true,
		},
		{
			name: "Negative vehicles",
			input: TrafficInput{
				IntersectionID: "A1",
				Timestamp:      time.Now(),
				Vehicles:       -5,
			},
			wantErr: true,
		},
		{
			name: "Future timestamp (too far)",
			input: TrafficInput{
				IntersectionID: "A1",
				Timestamp:      time.Now().Add(48 * time.Hour),
				Vehicles:       50,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateInput(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateInput() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestGenerateInputHash(t *testing.T) {
	input1 := TrafficInput{
		IntersectionID: "A1",
		Timestamp:      time.Date(2025, 10, 26, 12, 0, 0, 0, time.UTC),
		Vehicles:       50,
	}

	input2 := TrafficInput{
		IntersectionID: "A1",
		Timestamp:      time.Date(2025, 10, 26, 12, 0, 0, 0, time.UTC),
		Vehicles:       50,
	}

	input3 := TrafficInput{
		IntersectionID: "A1",
		Timestamp:      time.Date(2025, 10, 26, 12, 0, 0, 0, time.UTC),
		Vehicles:       51,
	}

	hash1 := GenerateInputHash(input1)
	hash2 := GenerateInputHash(input2)
	hash3 := GenerateInputHash(input3)

	if hash1 != hash2 {
		t.Error("Same inputs should generate same hash")
	}

	if hash1 == hash3 {
		t.Error("Different inputs should generate different hashes")
	}

	if len(hash1) == 0 {
		t.Error("Hash should not be empty")
	}
}

func TestMarshalUnmarshalInput(t *testing.T) {
	original := TrafficInput{
		IntersectionID: "A1",
		Timestamp:      time.Date(2025, 10, 26, 12, 0, 0, 0, time.UTC),
		Vehicles:       50,
	}

	data, err := MarshalInput(original)
	if err != nil {
		t.Fatalf("Failed to marshal input: %v", err)
	}

	unmarshaled, err := UnmarshalInput(data)
	if err != nil {
		t.Fatalf("Failed to unmarshal input: %v", err)
	}

	if unmarshaled.IntersectionID != original.IntersectionID {
		t.Errorf("IntersectionID mismatch: got %s, want %s", unmarshaled.IntersectionID, original.IntersectionID)
	}

	if unmarshaled.Vehicles != original.Vehicles {
		t.Errorf("Vehicles mismatch: got %d, want %d", unmarshaled.Vehicles, original.Vehicles)
	}
}

func BenchmarkPredict(b *testing.B) {
	model, _ := LoadModel()
	input := TrafficInput{
		IntersectionID: "A1",
		Timestamp:      time.Now(),
		Vehicles:       50,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		model.Predict(input)
	}
}

func BenchmarkGenerateInputHash(b *testing.B) {
	input := TrafficInput{
		IntersectionID: "A1",
		Timestamp:      time.Now(),
		Vehicles:       50,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		GenerateInputHash(input)
	}
}

