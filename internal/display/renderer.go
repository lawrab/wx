// Package display provides terminal rendering for weather data.
package display

import (
	"strings"

	"github.com/lrabbets/wx/internal/domain"
	"github.com/lrabbets/wx/internal/weather"
)

// RenderParams contains all parameters for rendering the complete weather display.
type RenderParams struct {
	Location *domain.Location     // Location information
	Weather  *weather.WeatherData // Full weather data (current + forecasts)
	Units    Units                // Measurement units
}

// Render produces the complete weather display as a styled string.
// Composes all sections with proper spacing between them.
func Render(params RenderParams) string {
	if params.Weather == nil {
		return ""
	}

	width := GetTerminalWidth()

	var sections []string

	// Get today's forecast for sunrise/sunset in current conditions
	var todayForecast *domain.DailyForecast
	if len(params.Weather.Daily) > 0 {
		todayForecast = &params.Weather.Daily[0]
	}

	// Current conditions (always shown - it's the core purpose)
	if params.Weather.Current != nil {
		currentSection := RenderCurrent(RenderCurrentParams{
			Weather:       params.Weather.Current,
			Location:      params.Location,
			TodayForecast: todayForecast,
			Units:         params.Units,
			TerminalWidth: width,
		})
		sections = append(sections, currentSection)
	}

	// Today summary section
	if len(params.Weather.Hourly) > 0 {
		todaySummary := RenderTodaySummary(params.Weather.Hourly, todayForecast, params.Units)
		if todaySummary != "" {
			sections = append(sections, todaySummary)
		}
	}

	// Hourly forecast section
	if len(params.Weather.Hourly) > 0 {
		hourlySection := RenderHourly(params.Weather.Hourly, params.Units, width)
		if hourlySection != "" {
			sections = append(sections, TitleStyle.Render("Hourly Forecast")+"\n"+hourlySection)
		}
	}

	// Daily forecast section
	if len(params.Weather.Daily) > 0 {
		dailySection := RenderDaily(params.Weather.Daily, params.Units, width)
		if dailySection != "" {
			sections = append(sections, TitleStyle.Render("7-Day Forecast")+"\n"+dailySection)
		}
	}

	// Join sections with spacing (2 blank lines per CONTEXT.md)
	spacer := strings.Repeat("\n", SectionSpacing+1) // +1 because Join adds between, not after
	result := strings.Join(sections, spacer)

	// Add trailing newline for clean output
	return result + "\n"
}
