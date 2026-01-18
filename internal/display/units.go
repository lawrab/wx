package display

import (
	"fmt"
	"time"
)

// Units represents the measurement system for display formatting.
type Units string

const (
	Metric   Units = "metric"
	Imperial Units = "imperial"
)

// FormatTemperature formats a temperature value with degree symbol and unit.
// Temperature is stored in Celsius and converted to Fahrenheit if imperial.
func FormatTemperature(celsius float64, units Units) string {
	if units == Imperial {
		fahrenheit := celsius*9/5 + 32
		return fmt.Sprintf("%.0f\u00b0F", fahrenheit)
	}
	return fmt.Sprintf("%.0f\u00b0C", celsius)
}

// FormatWindSpeed formats a wind speed value with unit label.
// Wind speed is stored in km/h and converted to mph if imperial.
func FormatWindSpeed(kmh float64, units Units) string {
	if units == Imperial {
		mph := kmh * 0.621371
		return fmt.Sprintf("%.0f mph", mph)
	}
	return fmt.Sprintf("%.0f km/h", kmh)
}

// FormatPrecipitation formats a precipitation value with unit label.
// Precipitation is stored in mm and converted to inches if imperial.
func FormatPrecipitation(mm float64, units Units) string {
	if units == Imperial {
		inches := mm / 25.4
		return fmt.Sprintf("%.1f in", inches)
	}
	return fmt.Sprintf("%.1f mm", mm)
}

// FormatUVIndex formats a UV index value with one decimal place.
func FormatUVIndex(uv float64) string {
	return fmt.Sprintf("%.1f", uv)
}

// FormatHumidity formats a humidity percentage with percent sign.
func FormatHumidity(percent int) string {
	return fmt.Sprintf("%d%%", percent)
}

// FormatTime formats a time value in 12-hour or 24-hour format.
// Default is 24-hour format per RESEARCH.md recommendation.
func FormatTime(t time.Time, use24h bool) string {
	if use24h {
		return t.Format("15:04")
	}
	return t.Format("3:04 PM")
}
