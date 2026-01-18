package location

import (
	"context"
	"testing"
	"time"
)

func TestGeoIPClient_Detect(t *testing.T) {
	client := NewGeoIPClient()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	loc, err := client.Detect(ctx)
	if err != nil {
		t.Fatalf("GeoIP detection failed: %v", err)
	}

	// Verify we got coordinates (actual values will vary by IP)
	if loc.Latitude == 0 && loc.Longitude == 0 {
		t.Error("Expected non-zero coordinates from GeoIP")
	}

	t.Logf("GeoIP detected: %s, %s (%.4f, %.4f)", loc.City, loc.Country, loc.Latitude, loc.Longitude)
}

func TestGeocodeClient_Geocode(t *testing.T) {
	client := NewGeocodeClient()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	loc, err := client.Geocode(ctx, "London")
	if err != nil {
		t.Fatalf("Geocode failed: %v", err)
	}

	// London should be approximately at 51.5, -0.1
	if loc.Latitude < 51.0 || loc.Latitude > 52.0 {
		t.Errorf("Expected London latitude ~51.5, got %.4f", loc.Latitude)
	}
	if loc.Longitude < -1.0 || loc.Longitude > 0.5 {
		t.Errorf("Expected London longitude ~-0.1, got %.4f", loc.Longitude)
	}

	t.Logf("Geocoded London: %s, %s, %s (%.4f, %.4f)", loc.City, loc.Admin1, loc.Country, loc.Latitude, loc.Longitude)
}

func TestGeocodeClient_NotFound(t *testing.T) {
	client := NewGeocodeClient()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	_, err := client.Geocode(ctx, "asdfghjklnotareallocation12345")
	if err == nil {
		t.Error("Expected error for nonexistent location")
	}
}

func TestResolver_ParseCoordinates(t *testing.T) {
	tests := []struct {
		input   string
		wantLat float64
		wantLon float64
		wantErr bool
	}{
		{"51.5,-0.1", 51.5, -0.1, false},
		{"51.5, -0.1", 51.5, -0.1, false},     // with space
		{" 51.5 , -0.1 ", 51.5, -0.1, false},  // extra spaces
		{"-33.8688,151.2093", -33.8688, 151.2093, false}, // Sydney
		{"London", 0, 0, true},                // not coordinates
		{"invalid,coords", 0, 0, true},        // not numbers
		{"", 0, 0, true},                      // empty
		{"91.0,0.0", 0, 0, true},              // lat out of range
		{"0.0,181.0", 0, 0, true},             // lon out of range
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			loc, err := parseCoordinates(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Errorf("parseCoordinates(%q) expected error, got nil", tt.input)
				}
				return
			}
			if err != nil {
				t.Errorf("parseCoordinates(%q) unexpected error: %v", tt.input, err)
				return
			}
			if loc.Latitude != tt.wantLat || loc.Longitude != tt.wantLon {
				t.Errorf("parseCoordinates(%q) = (%.4f, %.4f), want (%.4f, %.4f)",
					tt.input, loc.Latitude, loc.Longitude, tt.wantLat, tt.wantLon)
			}
		})
	}
}

func TestResolver_Resolve(t *testing.T) {
	geoIP := NewGeoIPClient()
	geocode := NewGeocodeClient()
	resolver := NewResolver(geoIP, geocode)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Test coordinate parsing (doesn't hit any API)
	t.Run("coordinates", func(t *testing.T) {
		loc, err := resolver.Resolve(ctx, "51.5,-0.1")
		if err != nil {
			t.Fatalf("Resolve coordinates failed: %v", err)
		}
		if loc.Latitude != 51.5 || loc.Longitude != -0.1 {
			t.Errorf("Got (%.4f, %.4f), want (51.5, -0.1)", loc.Latitude, loc.Longitude)
		}
	})

	// Test city name geocoding
	t.Run("city name", func(t *testing.T) {
		loc, err := resolver.Resolve(ctx, "Paris")
		if err != nil {
			t.Fatalf("Resolve city name failed: %v", err)
		}
		if loc.City != "Paris" {
			t.Errorf("Expected city Paris, got %s", loc.City)
		}
		t.Logf("Resolved Paris: %.4f, %.4f", loc.Latitude, loc.Longitude)
	})

	// Test empty input (GeoIP)
	t.Run("empty input (geoip)", func(t *testing.T) {
		loc, err := resolver.Resolve(ctx, "")
		if err != nil {
			t.Fatalf("Resolve empty failed: %v", err)
		}
		if loc.Latitude == 0 && loc.Longitude == 0 {
			t.Error("Expected non-zero coordinates from GeoIP")
		}
		t.Logf("GeoIP resolved: %s, %s (%.4f, %.4f)", loc.City, loc.Country, loc.Latitude, loc.Longitude)
	})
}
