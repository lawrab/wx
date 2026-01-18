package display

import (
	"strings"
	"time"

	"github.com/lrabbets/wx/internal/domain"
)

// RenderDaily renders a multi-day forecast grid.
// Shows 7 days with day name, icon, high/low temps, and precipitation.
func RenderDaily(forecasts []domain.DailyForecast, units Units, terminalWidth int) string {
	if len(forecasts) == 0 {
		return ""
	}

	// Limit to 7 days
	numDays := len(forecasts)
	if numDays > 7 {
		numDays = 7
	}

	// Calculate column width - need wider for high/low temps
	colWidth := 9 // Enough for "72F/52F" or wider temps
	totalWidth := numDays * colWidth

	// If terminal too narrow for 7 columns, use vertical layout
	if totalWidth > terminalWidth-2 {
		return renderDailyVertical(forecasts[:numDays], units)
	}

	return renderDailyHorizontal(forecasts[:numDays], units, colWidth)
}

// renderDailyHorizontal renders the daily forecast as columns.
func renderDailyHorizontal(forecasts []domain.DailyForecast, units Units, colWidth int) string {
	today := time.Now().Truncate(24 * time.Hour)

	// Build rows
	var dayRow, iconRow, tempRow, precipRow strings.Builder

	for _, f := range forecasts {
		// Day name - highlight today
		dayName := f.Date.Format("Mon")
		if f.Date.Truncate(24*time.Hour).Equal(today) {
			dayName = "Today"
		}
		dayRow.WriteString(padCenter(dayName, colWidth))

		// Mini icon (use daytime icons for daily view)
		icon := getMiniIcon(f.Condition, true)
		iconRow.WriteString(padCenter(icon, colWidth))

		// High/Low temps
		high := FormatTemperature(f.TemperatureMax, units)
		low := FormatTemperature(f.TemperatureMin, units)
		// Remove degree symbols for compactness
		high = strings.ReplaceAll(high, "\u00b0", "")
		low = strings.ReplaceAll(low, "\u00b0", "")
		temps := high + "/" + low
		tempRow.WriteString(padCenter(temps, colWidth))

		// Precipitation probability
		precipRow.WriteString(padCenter(FormatHumidity(f.PrecipitationProb), colWidth))
	}

	// Combine rows
	var result strings.Builder
	result.WriteString(SubtleStyle.Render(dayRow.String()))
	result.WriteString("\n")
	result.WriteString(iconRow.String())
	result.WriteString("\n")
	result.WriteString(TemperatureStyle.Render(tempRow.String()))
	result.WriteString("\n")
	result.WriteString(SubtleStyle.Render(precipRow.String()))

	return result.String()
}

// renderDailyVertical renders the daily forecast as a vertical list.
// Used when terminal is too narrow for horizontal layout.
func renderDailyVertical(forecasts []domain.DailyForecast, units Units) string {
	today := time.Now().Truncate(24 * time.Hour)

	var result strings.Builder

	for i, f := range forecasts {
		if i > 0 {
			result.WriteString("\n")
		}

		// Day name
		dayName := f.Date.Format("Mon")
		if f.Date.Truncate(24*time.Hour).Equal(today) {
			dayName = "Today"
		}

		// Build line: "Mon  o  72F/52F  45%"
		icon := getMiniIcon(f.Condition, true)
		high := FormatTemperature(f.TemperatureMax, units)
		low := FormatTemperature(f.TemperatureMin, units)
		high = strings.ReplaceAll(high, "\u00b0", "")
		low = strings.ReplaceAll(low, "\u00b0", "")
		precip := FormatHumidity(f.PrecipitationProb)

		line := padRight(dayName, 6) + icon + "  " +
			TemperatureStyle.Render(padRight(high+"/"+low, 10)) +
			SubtleStyle.Render(precip)

		result.WriteString(line)
	}

	return result.String()
}

// padRight pads text to the right to fill width.
func padRight(text string, width int) string {
	if len(text) >= width {
		return text
	}
	return text + strings.Repeat(" ", width-len(text))
}
