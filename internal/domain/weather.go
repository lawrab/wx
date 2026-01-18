package domain

// Condition represents the weather condition type derived from WMO weather codes.
type Condition int

const (
	ConditionClear Condition = iota
	ConditionPartlyCloudy
	ConditionCloudy
	ConditionFog
	ConditionDrizzle
	ConditionRain
	ConditionFreezingRain
	ConditionSnow
	ConditionShowers
	ConditionThunderstorm
)

// Weather represents current weather data.
type Weather struct {
	Temperature   float64   // Temperature in degrees (Celsius by default)
	FeelsLike     float64   // Apparent temperature
	Humidity      int       // Relative humidity percentage
	Precipitation float64   // Precipitation amount in mm
	CloudCover    int       // Cloud cover percentage
	WindSpeed     float64   // Wind speed in km/h
	WindDirection int       // Wind direction in degrees
	WindGusts     float64   // Wind gust speed in km/h
	UVIndex       float64   // Current UV index
	Condition     Condition // Weather condition
	IsDay         bool      // True if daytime
	Time          string    // Observation time
}

// MapWeatherCode converts a WMO weather code to a Condition.
// Source: https://gist.github.com/stellasphere/9490c195ed2b53c707087c8c2db4ec0c
func MapWeatherCode(code int) Condition {
	switch code {
	case 0:
		return ConditionClear
	case 1, 2:
		return ConditionPartlyCloudy
	case 3:
		return ConditionCloudy
	case 45, 48:
		return ConditionFog
	case 51, 53, 55:
		return ConditionDrizzle
	case 56, 57, 66, 67:
		return ConditionFreezingRain
	case 61, 63, 65:
		return ConditionRain
	case 71, 73, 75, 77, 85, 86:
		return ConditionSnow
	case 80, 81, 82:
		return ConditionShowers
	case 95, 96, 99:
		return ConditionThunderstorm
	default:
		return ConditionClear
	}
}

// WeatherCodeDescriptions maps WMO weather codes to human-readable descriptions.
var WeatherCodeDescriptions = map[int]string{
	0:  "Clear sky",
	1:  "Mainly clear",
	2:  "Partly cloudy",
	3:  "Overcast",
	45: "Fog",
	48: "Depositing rime fog",
	51: "Light drizzle",
	53: "Moderate drizzle",
	55: "Dense drizzle",
	56: "Light freezing drizzle",
	57: "Dense freezing drizzle",
	61: "Slight rain",
	63: "Moderate rain",
	65: "Heavy rain",
	66: "Light freezing rain",
	67: "Heavy freezing rain",
	71: "Slight snow",
	73: "Moderate snow",
	75: "Heavy snow",
	77: "Snow grains",
	80: "Slight showers",
	81: "Moderate showers",
	82: "Violent showers",
	85: "Slight snow showers",
	86: "Heavy snow showers",
	95: "Thunderstorm",
	96: "Thunderstorm with slight hail",
	99: "Thunderstorm with heavy hail",
}
