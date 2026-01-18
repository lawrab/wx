package domain

import "time"

// HourlyForecast represents weather forecast data for a single hour.
type HourlyForecast struct {
	Time             time.Time // Hour timestamp
	Temperature      float64   // Temperature in Celsius
	Condition        Condition // Weather condition
	PrecipitationProb int      // Precipitation probability percentage (0-100)
	IsDay            bool      // True if daytime (for icon selection)
}

// DailyForecast represents weather forecast data for a single day.
type DailyForecast struct {
	Date             time.Time // Day date
	TemperatureMax   float64   // High temperature in Celsius
	TemperatureMin   float64   // Low temperature in Celsius
	Condition        Condition // Dominant weather condition for day
	PrecipitationProb int      // Max precipitation probability percentage (0-100)
	Sunrise          time.Time // Sunrise time
	Sunset           time.Time // Sunset time
	UVIndexMax       float64   // Maximum UV index for the day
}
