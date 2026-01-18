package location

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/lrabbets/wx/internal/domain"
)

const (
	// geocodeEndpoint is the Open-Meteo Geocoding API endpoint.
	geocodeEndpoint = "https://geocoding-api.open-meteo.com/v1/search"
)

// geocodingResponse represents the response from Open-Meteo Geocoding API.
type geocodingResponse struct {
	Results []geocodingResult `json:"results"`
}

// geocodingResult represents a single location result.
type geocodingResult struct {
	ID          int     `json:"id"`
	Name        string  `json:"name"`
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
	Elevation   float64 `json:"elevation"`
	Timezone    string  `json:"timezone"`
	CountryCode string  `json:"country_code"`
	Country     string  `json:"country"`
	Admin1      string  `json:"admin1"` // State/region for disambiguation
	Population  int     `json:"population"`
}

// GeocodeClient provides city name to coordinates resolution using Open-Meteo.
type GeocodeClient struct {
	httpClient *http.Client
}

// NewGeocodeClient creates a new geocoding client with a 10 second timeout.
func NewGeocodeClient() *GeocodeClient {
	return &GeocodeClient{
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// Geocode resolves a city name to geographic coordinates.
// Returns the first (most relevant) result from Open-Meteo Geocoding API.
func (c *GeocodeClient) Geocode(ctx context.Context, query string) (*domain.Location, error) {
	reqURL := fmt.Sprintf("%s?name=%s&count=5&language=en",
		geocodeEndpoint,
		url.QueryEscape(query),
	)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("geocode: failed to create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("geocode: request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("geocode: unexpected status: %s", resp.Status)
	}

	var result geocodingResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("geocode: failed to decode response: %w", err)
	}

	if len(result.Results) == 0 {
		return nil, fmt.Errorf("location not found: %s", query)
	}

	// Take first result (highest relevance by population/importance)
	r := result.Results[0]
	return &domain.Location{
		Latitude:  r.Latitude,
		Longitude: r.Longitude,
		City:      r.Name,
		Country:   r.Country,
		Admin1:    r.Admin1, // For disambiguation (e.g., "London, England" vs "London, Ontario")
		Timezone:  r.Timezone,
	}, nil
}
