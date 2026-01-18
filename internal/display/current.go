package display

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/lrabbets/wx/internal/domain"
)

// NarrowWidthBreakpoint is the width below which we stack icon above temperature.
const NarrowWidthBreakpoint = 60

// RenderCurrentParams contains all parameters for rendering current conditions.
type RenderCurrentParams struct {
	Weather       *domain.Weather       // Current weather data
	Location      *domain.Location      // Location information
	TodayForecast *domain.DailyForecast // Today's forecast for sunrise/sunset
	Units         Units                 // Measurement units
	TerminalWidth int                   // Terminal width for layout
}

// RenderCurrent renders the current weather conditions section.
// Returns a styled string with hero icon, large temperature, and all details.
func RenderCurrent(params RenderCurrentParams) string {
	w := params.Weather
	loc := params.Location
	units := params.Units
	width := params.TerminalWidth

	// Build location string
	locationStr := buildLocationString(loc)

	// Get weather icon
	iconLines := GetWeatherIcon(w.Condition, w.IsDay)
	iconStr := strings.Join(iconLines, "\n")

	// Get large temperature
	tempLines := RenderLargeTemperature(w.Temperature, units)
	tempStr := strings.Join(tempLines, "\n")

	// Apply temperature styling
	styledTemp := TemperatureStyle.Render(tempStr)

	// Feels like line
	feelsLike := SubtleStyle.Render(fmt.Sprintf("Feels like: %s", FormatTemperature(w.FeelsLike, units)))

	// Combine temperature with feels like
	tempBlock := lipgloss.JoinVertical(lipgloss.Left, styledTemp, feelsLike)

	// Create hero section (icon + temperature)
	var heroSection string
	if width < NarrowWidthBreakpoint {
		// Stack vertically for narrow terminals
		heroSection = lipgloss.JoinVertical(lipgloss.Left, iconStr, "", tempBlock)
	} else {
		// Side by side for normal width
		// Add spacing between icon and temperature
		spacer := strings.Repeat(" ", 4)
		heroSection = lipgloss.JoinHorizontal(lipgloss.Top, iconStr, spacer, tempBlock)
	}

	// Build details section
	conditionName := GetConditionName(w.Condition)
	conditionLine := ConditionStyle.Render(fmt.Sprintf("Condition: %s", conditionName))

	// Wind with direction and gusts
	windDir := degreeToDirection(w.WindDirection)
	windStr := fmt.Sprintf("Wind: %s %s", FormatWindSpeed(w.WindSpeed, units), windDir)
	if w.WindGusts > 0 {
		windStr += fmt.Sprintf(" (gusts %s)", FormatWindSpeed(w.WindGusts, units))
	}

	// Build detail lines
	humidityStr := fmt.Sprintf("Humidity: %s", FormatHumidity(w.Humidity))
	precipStr := fmt.Sprintf("Precipitation: %s", FormatPrecipitation(w.Precipitation, units))
	uvStr := fmt.Sprintf("UV Index: %s", FormatUVIndex(w.UVIndex))

	var detailLines []string
	if width < NarrowWidthBreakpoint {
		// Single column for narrow terminals
		detailLines = []string{
			conditionLine,
			humidityStr,
			windStr,
			precipStr,
			uvStr,
		}
	} else {
		// Two columns for wider terminals
		line1 := fmt.Sprintf("%-20s %s", humidityStr, windStr)
		line2 := fmt.Sprintf("%-20s %s", precipStr, uvStr)
		detailLines = []string{
			conditionLine,
			line1,
			line2,
		}
	}

	// Add sunrise/sunset if available
	if params.TodayForecast != nil {
		tf := params.TodayForecast
		sunriseStr := fmt.Sprintf("Sunrise: %s", FormatTime(tf.Sunrise, true))
		sunsetStr := fmt.Sprintf("Sunset: %s", FormatTime(tf.Sunset, true))
		if width < NarrowWidthBreakpoint {
			detailLines = append(detailLines, sunriseStr, sunsetStr)
		} else {
			sunLine := fmt.Sprintf("%-20s %s", sunriseStr, sunsetStr)
			detailLines = append(detailLines, sunLine)
		}
	}

	detailsSection := strings.Join(detailLines, "\n")

	// Build location header
	locationHeader := TitleStyle.Render(locationStr)

	// Combine all sections vertically
	// Leave spacing for the caller to handle between major sections
	result := lipgloss.JoinVertical(lipgloss.Left,
		locationHeader,
		"",
		heroSection,
		"",
		detailsSection,
	)

	return result
}

// buildLocationString creates a display string from a location.
func buildLocationString(loc *domain.Location) string {
	if loc == nil {
		return "Unknown Location"
	}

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
	return locationStr
}

// degreeToDirection converts a wind direction in degrees to a cardinal direction.
// Uses 16-point compass (N, NNE, NE, ENE, E, ESE, SE, SSE, S, SSW, SW, WSW, W, WNW, NW, NNW).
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
