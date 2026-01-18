package weather

import (
	"context"
	"testing"
	"time"
)

func TestOpenMeteoClient_GetCurrent(t *testing.T) {
	// Skip in CI environments without network access
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	client := NewOpenMeteoClient()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	// Test with London coordinates
	weather, err := client.GetCurrent(ctx, 51.5074, -0.1278)
	if err != nil {
		t.Fatalf("GetCurrent() error: %v", err)
	}

	// Basic sanity checks
	if weather.Temperature < -50 || weather.Temperature > 60 {
		t.Errorf("Temperature %f seems unreasonable", weather.Temperature)
	}

	if weather.Humidity < 0 || weather.Humidity > 100 {
		t.Errorf("Humidity %d outside 0-100 range", weather.Humidity)
	}

	if weather.WindSpeed < 0 {
		t.Errorf("WindSpeed %f is negative", weather.WindSpeed)
	}

	if weather.WindDirection < 0 || weather.WindDirection > 360 {
		t.Errorf("WindDirection %d outside 0-360 range", weather.WindDirection)
	}

	if weather.CloudCover < 0 || weather.CloudCover > 100 {
		t.Errorf("CloudCover %d outside 0-100 range", weather.CloudCover)
	}

	if weather.Time == "" {
		t.Error("Time is empty")
	}

	t.Logf("Weather for London: %+v", weather)
}
