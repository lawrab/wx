// Package location provides services for detecting and resolving geographic locations.
package location

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/lrabbets/wx/internal/domain"
)

// LocationService defines the interface for detecting a user's location.
type LocationService interface {
	Detect(ctx context.Context) (*domain.Location, error)
}

// Resolver handles location resolution from various input formats.
type Resolver struct {
	geoIP   *GeoIPClient
	geocode *GeocodeClient
}

// NewResolver creates a new location resolver with the provided clients.
func NewResolver(geoIP *GeoIPClient, geocode *GeocodeClient) *Resolver {
	return &Resolver{
		geoIP:   geoIP,
		geocode: geocode,
	}
}

// Resolve determines the location based on the input string.
// Resolution logic:
// 1. If input is empty, use GeoIP detection
// 2. If input contains comma and looks like coords (e.g., "51.5,-0.1"), parse as lat,lon
// 3. Otherwise, geocode as city name
func (r *Resolver) Resolve(ctx context.Context, input string) (*domain.Location, error) {
	input = strings.TrimSpace(input)

	// Empty input: use IP geolocation
	if input == "" {
		return r.geoIP.Detect(ctx)
	}

	// Check if input looks like coordinates (contains comma with valid floats)
	if loc, err := parseCoordinates(input); err == nil {
		return loc, nil
	}

	// Otherwise, geocode as city name
	return r.geocode.Geocode(ctx, input)
}

// parseCoordinates attempts to parse a string as "lat,lon" coordinates.
// Supports formats like "51.5,-0.1" or "51.5, -0.1" (with optional space).
func parseCoordinates(input string) (*domain.Location, error) {
	// Must contain a comma
	if !strings.Contains(input, ",") {
		return nil, fmt.Errorf("not coordinates: no comma")
	}

	parts := strings.SplitN(input, ",", 2)
	if len(parts) != 2 {
		return nil, fmt.Errorf("not coordinates: invalid format")
	}

	latStr := strings.TrimSpace(parts[0])
	lonStr := strings.TrimSpace(parts[1])

	lat, err := strconv.ParseFloat(latStr, 64)
	if err != nil {
		return nil, fmt.Errorf("not coordinates: invalid latitude")
	}

	lon, err := strconv.ParseFloat(lonStr, 64)
	if err != nil {
		return nil, fmt.Errorf("not coordinates: invalid longitude")
	}

	// Basic validation for coordinate ranges
	if lat < -90 || lat > 90 {
		return nil, fmt.Errorf("latitude out of range: %f", lat)
	}
	if lon < -180 || lon > 180 {
		return nil, fmt.Errorf("longitude out of range: %f", lon)
	}

	return &domain.Location{
		Latitude:  lat,
		Longitude: lon,
	}, nil
}
