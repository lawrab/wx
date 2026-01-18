// Package cli provides the command-line interface for wx.
package cli

import (
	"context"
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/lrabbets/wx/internal/animation"
	"github.com/lrabbets/wx/internal/animation/scenes"
	"github.com/lrabbets/wx/internal/config"
	"github.com/lrabbets/wx/internal/display"
	"github.com/lrabbets/wx/internal/location"
	"github.com/lrabbets/wx/internal/weather"
)

var locationFlag string
var unitsFlag string
var animateFlag bool

var rootCmd = &cobra.Command{
	Use:   "wx [location]",
	Short: "Beautiful weather in your terminal",
	Long:  "wx displays current weather conditions with location auto-detection or manual specification.",
	Args:  cobra.MaximumNArgs(1),
	RunE:  runWeather,
}

func init() {
	rootCmd.Flags().StringVarP(&locationFlag, "location", "l", "", "Location override (city name or lat,lon)")
	rootCmd.Flags().StringVarP(&unitsFlag, "units", "u", "", "Units: metric or imperial")
	rootCmd.Flags().BoolVarP(&animateFlag, "animate", "a", false, "Show animated weather scene")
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

	// Fetch weather (using GetWeather for full forecast data)
	weatherData, err := weatherClient.GetWeather(ctx, loc.Latitude, loc.Longitude)
	if err != nil {
		return fmt.Errorf("failed to fetch weather: %w", err)
	}

	// Determine units (priority: flag > config > default metric)
	units := display.Metric
	if unitsFlag != "" {
		if unitsFlag == "imperial" {
			units = display.Imperial
		}
	} else if cfg.Units == "imperial" {
		units = display.Imperial
	}

	// Check for animation mode
	if animateFlag {
		current := weatherData.Current
		scene := scenes.NewScene(current.Condition, current.IsDay, current.CloudCover)
		return animation.Run(animation.RunParams{
			Scene:    scene,
			Weather:  current,
			Location: loc,
			Units:    units,
		})
	}

	// Render and print weather display
	output := display.Render(display.RenderParams{
		Location: loc,
		Weather:  weatherData,
		Units:    units,
	})
	fmt.Print(output)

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
