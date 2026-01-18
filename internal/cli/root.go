// Package cli provides the command-line interface for wx.
package cli

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/lrabbets/wx/internal/config"
	"github.com/lrabbets/wx/internal/domain"
	"github.com/lrabbets/wx/internal/location"
	"github.com/lrabbets/wx/internal/weather"
)

var locationFlag string

var rootCmd = &cobra.Command{
	Use:   "wx [location]",
	Short: "Beautiful weather in your terminal",
	Long:  "wx displays current weather conditions with location auto-detection or manual specification.",
	Args:  cobra.MaximumNArgs(1),
	RunE:  runWeather,
}

func init() {
	rootCmd.Flags().StringVarP(&locationFlag, "location", "l", "", "Location override (city name or lat,lon)")
}

// Execute runs the root command.
func Execute() error {
	return rootCmd.Execute()
}

// runWeather is the main command logic.
func runWeather(cmd *cobra.Command, args []string) error {
	// Create context with 30 second timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Create services
	geoIP := location.NewGeoIPClient()
	geocode := location.NewGeocodeClient()
	weatherClient := weather.NewOpenMeteoClient()

	// Create resolver
	resolver := location.NewResolver(geoIP, geocode)

	// Determine location input
	input := determineLocationInput(args, cfg)

	// Resolve location
	loc, err := resolver.Resolve(ctx, input)
	if err != nil {
		return fmt.Errorf("failed to determine location: %w", err)
	}

	// Fetch weather
	w, err := weatherClient.GetCurrent(ctx, loc.Latitude, loc.Longitude)
	if err != nil {
		return fmt.Errorf("failed to fetch weather: %w", err)
	}

	// Print weather output
	printWeather(loc, w)

	return nil
}

// determineLocationInput determines what location input to use based on flags, args, and config.
func determineLocationInput(args []string, cfg *config.Config) string {
	// Priority: --location flag > positional arg > config location > empty (GeoIP)
	if locationFlag != "" {
		return locationFlag
	}

	if len(args) > 0 {
		return args[0]
	}

	if cfg.HasLocation() {
		// Return coordinates from config
		return fmt.Sprintf("%f,%f", cfg.Location.Latitude, cfg.Location.Longitude)
	}

	// Empty triggers GeoIP detection
	return ""
}

// printWeather outputs the weather data to stdout.
func printWeather(loc *domain.Location, w *domain.Weather) {
	// Build location string
	locationStr := loc.City
	if loc.Country != "" {
		if locationStr != "" {
			locationStr += ", " + loc.Country
		} else {
			locationStr = loc.Country
		}
	}
	if locationStr == "" {
		locationStr = fmt.Sprintf("%.4f, %.4f", loc.Latitude, loc.Longitude)
	}

	// Get weather condition description
	conditionDesc := getConditionDescription(w.Condition)

	// Get wind direction
	windDir := degreeToDirection(w.WindDirection)

	fmt.Fprintf(os.Stdout, "Weather for %s\n\n", locationStr)
	fmt.Fprintf(os.Stdout, "Temperature: %.1f°C (feels like %.1f°C)\n", w.Temperature, w.FeelsLike)
	fmt.Fprintf(os.Stdout, "Conditions: %s\n", conditionDesc)
	fmt.Fprintf(os.Stdout, "Humidity: %d%%\n", w.Humidity)
	fmt.Fprintf(os.Stdout, "Wind: %.1f km/h %s\n", w.WindSpeed, windDir)
	fmt.Fprintf(os.Stdout, "Precipitation: %.1f mm\n", w.Precipitation)
}

// getConditionDescription returns a human-readable description for a weather condition.
func getConditionDescription(c domain.Condition) string {
	switch c {
	case domain.ConditionClear:
		return "Clear sky"
	case domain.ConditionPartlyCloudy:
		return "Partly cloudy"
	case domain.ConditionCloudy:
		return "Cloudy"
	case domain.ConditionFog:
		return "Fog"
	case domain.ConditionDrizzle:
		return "Drizzle"
	case domain.ConditionRain:
		return "Rain"
	case domain.ConditionFreezingRain:
		return "Freezing rain"
	case domain.ConditionSnow:
		return "Snow"
	case domain.ConditionShowers:
		return "Showers"
	case domain.ConditionThunderstorm:
		return "Thunderstorm"
	default:
		return "Unknown"
	}
}

// degreeToDirection converts a wind direction in degrees to a cardinal direction.
func degreeToDirection(deg int) string {
	directions := []string{"N", "NNE", "NE", "ENE", "E", "ESE", "SE", "SSE",
		"S", "SSW", "SW", "WSW", "W", "WNW", "NW", "NNW"}

	// Normalize to 0-360
	deg = deg % 360
	if deg < 0 {
		deg += 360
	}

	// Each direction covers 22.5 degrees
	index := int(float64(deg)/22.5+0.5) % 16
	return directions[index]
}
