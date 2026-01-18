package display

import (
	"fmt"
	"strings"
	"time"

	"github.com/lrabbets/wx/internal/domain"
)

// RenderTodaySummary renders a brief rest-of-today forecast.
// Shows high/low remaining, significant weather changes, and sunset.
func RenderTodaySummary(hourly []domain.HourlyForecast, daily *domain.DailyForecast, units Units) string {
	if len(hourly) == 0 {
		return ""
	}

	now := time.Now()

	// Filter to remaining hours today
	var remaining []domain.HourlyForecast
	todayEnd := time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 59, 0, now.Location())
	for _, f := range hourly {
		if f.Time.After(now) && f.Time.Before(todayEnd) {
			remaining = append(remaining, f)
		}
	}

	if len(remaining) == 0 {
		return TitleStyle.Render("Rest of Today") + "\n" +
			SubtleStyle.Render("No more forecast hours today")
	}

	var result strings.Builder
	result.WriteString(TitleStyle.Render("Rest of Today"))
	result.WriteString("\n")

	// Find high and low for remaining hours
	var highTemp, lowTemp float64
	var highTime, lowTime time.Time
	highTemp = remaining[0].Temperature
	lowTemp = remaining[0].Temperature
	highTime = remaining[0].Time
	lowTime = remaining[0].Time

	for _, f := range remaining {
		if f.Temperature > highTemp {
			highTemp = f.Temperature
			highTime = f.Time
		}
		if f.Temperature < lowTemp {
			lowTemp = f.Temperature
			lowTime = f.Time
		}
	}

	// High/Low line
	highStr := FormatTemperature(highTemp, units) + " at " + highTime.Format("3PM")
	lowStr := FormatTemperature(lowTemp, units)
	if lowTime.Hour() >= 18 {
		lowStr += " tonight"
	} else {
		lowStr += " at " + lowTime.Format("3PM")
	}
	result.WriteString(TemperatureStyle.Render("High " + highStr))
	result.WriteString(" | ")
	result.WriteString("Low " + lowStr)
	result.WriteString("\n")

	// Find significant weather event (first precipitation or condition change)
	event := findSignificantEvent(remaining)
	if event != "" {
		result.WriteString(event)
		result.WriteString("\n")
	}

	// Sunset time from daily forecast
	if daily != nil && !daily.Sunset.IsZero() {
		result.WriteString(SubtleStyle.Render("Sunset " + FormatTime(daily.Sunset, false)))
	}

	return result.String()
}

// findSignificantEvent scans hourly forecasts for notable weather changes.
// Returns a user-friendly string like "Rain likely after 5PM".
func findSignificantEvent(forecasts []domain.HourlyForecast) string {
	if len(forecasts) == 0 {
		return ""
	}

	// Track first occurrence of precipitation conditions
	for _, f := range forecasts {
		switch f.Condition {
		case domain.ConditionRain, domain.ConditionShowers:
			return fmt.Sprintf("Rain likely after %s", f.Time.Format("3PM"))
		case domain.ConditionSnow:
			return fmt.Sprintf("Snow expected after %s", f.Time.Format("3PM"))
		case domain.ConditionThunderstorm:
			return fmt.Sprintf("Thunderstorms possible after %s", f.Time.Format("3PM"))
		case domain.ConditionDrizzle:
			return fmt.Sprintf("Drizzle expected after %s", f.Time.Format("3PM"))
		case domain.ConditionFreezingRain:
			return fmt.Sprintf("Freezing rain warning after %s", f.Time.Format("3PM"))
		}
	}

	// Check for high precipitation probability even if condition doesn't show it
	for _, f := range forecasts {
		if f.PrecipitationProb >= 60 {
			return fmt.Sprintf("Precipitation likely (%d%%) around %s",
				f.PrecipitationProb, f.Time.Format("3PM"))
		}
	}

	// Check for clearing if currently cloudy
	if forecasts[0].Condition == domain.ConditionCloudy ||
		forecasts[0].Condition == domain.ConditionFog {
		for _, f := range forecasts {
			if f.Condition == domain.ConditionClear ||
				f.Condition == domain.ConditionPartlyCloudy {
				return fmt.Sprintf("Clearing expected around %s", f.Time.Format("3PM"))
			}
		}
	}

	return ""
}
