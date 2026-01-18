package display

import (
	"strings"
	"time"

	"github.com/lrabbets/wx/internal/domain"
)

// Mini icons for compact hourly display
var miniIcons = map[domain.Condition]struct{ day, night string }{
	domain.ConditionClear:        {"o", "*"},
	domain.ConditionPartlyCloudy: {"~", "~"},
	domain.ConditionCloudy:       {"=", "="},
	domain.ConditionFog:          {"-", "-"},
	domain.ConditionDrizzle:      {"'", "'"},
	domain.ConditionRain:         {"'", "'"},
	domain.ConditionFreezingRain: {"'", "'"},
	domain.ConditionSnow:         {"*", "*"},
	domain.ConditionShowers:      {"'", "'"},
	domain.ConditionThunderstorm: {"/", "/"},
}

// getMiniIcon returns a single-character icon for the condition.
func getMiniIcon(condition domain.Condition, isDay bool) string {
	icons, ok := miniIcons[condition]
	if !ok {
		return "?"
	}
	if isDay {
		return icons.day
	}
	return icons.night
}

// RenderHourly renders a horizontal timeline of hourly forecasts.
// Shows hours as columns with time, temperature, icon, and precipitation.
func RenderHourly(forecasts []domain.HourlyForecast, units Units, terminalWidth int) string {
	if len(forecasts) == 0 {
		return ""
	}

	// Filter to future hours only
	now := time.Now()
	var future []domain.HourlyForecast
	for _, f := range forecasts {
		if f.Time.After(now) || f.Time.Hour() == now.Hour() {
			future = append(future, f)
		}
	}

	if len(future) == 0 {
		return ""
	}

	// Calculate number of columns based on terminal width
	// Each column is 6 chars wide (5 content + 1 space)
	colWidth := 6
	maxCols := (terminalWidth - 2) / colWidth // Leave some margin
	if maxCols < 6 {
		maxCols = 6
	}
	if maxCols > 12 {
		maxCols = 12
	}

	// Limit to available forecasts
	numCols := maxCols
	if numCols > len(future) {
		numCols = len(future)
	}

	// Build rows
	var timeRow, tempRow, iconRow, precipRow strings.Builder

	for i := 0; i < numCols; i++ {
		f := future[i]

		// Time column - "Now" for current hour, otherwise hour
		var timeLabel string
		if i == 0 && f.Time.Hour() == now.Hour() {
			timeLabel = "Now"
		} else {
			timeLabel = f.Time.Format("3PM")
		}
		timeRow.WriteString(padCenter(timeLabel, colWidth))

		// Temperature column
		temp := FormatTemperature(f.Temperature, units)
		// Remove degree symbol if needed for space
		temp = strings.ReplaceAll(temp, "\u00b0", "")
		tempRow.WriteString(padCenter(temp, colWidth))

		// Icon column
		icon := getMiniIcon(f.Condition, f.IsDay)
		iconRow.WriteString(padCenter(icon, colWidth))

		// Precipitation column (only show if > 20%)
		if f.PrecipitationProb > 20 {
			precipRow.WriteString(padCenter(FormatHumidity(f.PrecipitationProb), colWidth))
		} else {
			precipRow.WriteString(strings.Repeat(" ", colWidth))
		}
	}

	// Combine rows
	var result strings.Builder
	result.WriteString(SubtleStyle.Render(timeRow.String()))
	result.WriteString("\n")
	result.WriteString(TemperatureStyle.Render(tempRow.String()))
	result.WriteString("\n")
	result.WriteString(iconRow.String())
	result.WriteString("\n")
	result.WriteString(SubtleStyle.Render(precipRow.String()))

	return result.String()
}

// padCenter centers text within a given width.
func padCenter(text string, width int) string {
	textLen := len(text)
	if textLen >= width {
		return text[:width]
	}
	leftPad := (width - textLen) / 2
	rightPad := width - textLen - leftPad
	return strings.Repeat(" ", leftPad) + text + strings.Repeat(" ", rightPad)
}
