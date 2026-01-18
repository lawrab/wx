package weather

import (
	"context"

	"github.com/lrabbets/wx/internal/domain"
)

// WeatherService defines the interface for fetching weather data.
type WeatherService interface {
	// GetCurrent fetches current weather conditions for the given coordinates.
	GetCurrent(ctx context.Context, lat, lon float64) (*domain.Weather, error)
}
