package location

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/lrabbets/wx/internal/domain"
)

const (
	// geoIPEndpoint is the ip-api.com endpoint for IP geolocation.
	// Note: HTTP only for free tier, HTTPS requires paid subscription.
	geoIPEndpoint = "http://ip-api.com/json/"
)

// ipAPIResponse represents the response from ip-api.com.
type ipAPIResponse struct {
	Status      string  `json:"status"`  // "success" or "fail"
	Message     string  `json:"message"` // error message if fail
	Country     string  `json:"country"`
	CountryCode string  `json:"countryCode"`
	Region      string  `json:"region"`
	City        string  `json:"city"`
	Lat         float64 `json:"lat"`
	Lon         float64 `json:"lon"`
	Timezone    string  `json:"timezone"`
}

// GeoIPClient provides IP-based geolocation using ip-api.com.
type GeoIPClient struct {
	httpClient *http.Client
}

// NewGeoIPClient creates a new GeoIP client with a 10 second timeout.
func NewGeoIPClient() *GeoIPClient {
	return &GeoIPClient{
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// Detect returns the user's location based on their IP address.
// Uses ip-api.com free tier (HTTP only, 45 requests/minute limit).
func (c *GeoIPClient) Detect(ctx context.Context) (*domain.Location, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, geoIPEndpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("geoip: failed to create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("geoip: request failed: %w", err)
	}
	defer resp.Body.Close()

	// Handle rate limiting (45 requests/minute)
	if resp.StatusCode == http.StatusTooManyRequests {
		ttl := resp.Header.Get("X-Ttl")
		return nil, fmt.Errorf("geoip: rate limited, retry after %s seconds", ttl)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("geoip: unexpected status: %s", resp.Status)
	}

	var result ipAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("geoip: failed to decode response: %w", err)
	}

	if result.Status != "success" {
		return nil, fmt.Errorf("geoip: detection failed: %s", result.Message)
	}

	return &domain.Location{
		Latitude:  result.Lat,
		Longitude: result.Lon,
		City:      result.City,
		Country:   result.Country,
		Admin1:    result.Region,
		Timezone:  result.Timezone,
	}, nil
}
