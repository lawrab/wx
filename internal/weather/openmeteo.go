package weather

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/lrabbets/wx/internal/domain"
)

// WeatherResponse represents the Open-Meteo API response structure for current + forecast data.
type WeatherResponse struct {
	Latitude             float64 `json:"latitude"`
	Longitude            float64 `json:"longitude"`
	Elevation            float64 `json:"elevation"`
	GenerationTimeMs     float64 `json:"generationtime_ms"`
	UTCOffsetSeconds     int     `json:"utc_offset_seconds"`
	Timezone             string  `json:"timezone"`
	TimezoneAbbreviation string  `json:"timezone_abbreviation"`
	Current              struct {
		Time             string  `json:"time"`
		Interval         int     `json:"interval"`
		Temperature2m    float64 `json:"temperature_2m"`
		RelativeHumidity int     `json:"relative_humidity_2m"`
		ApparentTemp     float64 `json:"apparent_temperature"`
		IsDay            int     `json:"is_day"`
		Precipitation    float64 `json:"precipitation"`
		WeatherCode      int     `json:"weather_code"`
		CloudCover       int     `json:"cloud_cover"`
		WindSpeed10m     float64 `json:"wind_speed_10m"`
		WindDirection10m int     `json:"wind_direction_10m"`
		WindGusts10m     float64 `json:"wind_gusts_10m"`
		UVIndex          float64 `json:"uv_index"`
	} `json:"current"`
	CurrentUnits struct {
		Temperature2m    string `json:"temperature_2m"`
		RelativeHumidity string `json:"relative_humidity_2m"`
		ApparentTemp     string `json:"apparent_temperature"`
		Precipitation    string `json:"precipitation"`
		CloudCover       string `json:"cloud_cover"`
		WindSpeed10m     string `json:"wind_speed_10m"`
		WindDirection10m string `json:"wind_direction_10m"`
		WindGusts10m     string `json:"wind_gusts_10m"`
	} `json:"current_units"`
	Hourly struct {
		Time                     []string  `json:"time"`
		Temperature2m            []float64 `json:"temperature_2m"`
		WeatherCode              []int     `json:"weather_code"`
		PrecipitationProbability []int     `json:"precipitation_probability"`
		IsDay                    []int     `json:"is_day"`
	} `json:"hourly"`
	Daily struct {
		Time                       []string  `json:"time"`
		WeatherCode                []int     `json:"weather_code"`
		Temperature2mMax           []float64 `json:"temperature_2m_max"`
		Temperature2mMin           []float64 `json:"temperature_2m_min"`
		Sunrise                    []string  `json:"sunrise"`
		Sunset                     []string  `json:"sunset"`
		UVIndexMax                 []float64 `json:"uv_index_max"`
		PrecipitationProbabilityMax []int    `json:"precipitation_probability_max"`
	} `json:"daily"`
}

// WeatherData holds all weather information: current conditions plus forecasts.
type WeatherData struct {
	Current *domain.Weather
	Hourly  []domain.HourlyForecast
	Daily   []domain.DailyForecast
}

// OpenMeteoClient implements WeatherService using the Open-Meteo API.
type OpenMeteoClient struct {
	httpClient *http.Client
	baseURL    string
}

// NewOpenMeteoClient creates a new Open-Meteo weather client.
func NewOpenMeteoClient() *OpenMeteoClient {
	return &OpenMeteoClient{
		httpClient: &http.Client{Timeout: 10 * time.Second},
		baseURL:    "https://api.open-meteo.com/v1",
	}
}

// GetWeather fetches current weather plus hourly and daily forecasts for the given coordinates.
func (c *OpenMeteoClient) GetWeather(ctx context.Context, lat, lon float64) (*WeatherData, error) {
	url := fmt.Sprintf(
		"%s/forecast?latitude=%.4f&longitude=%.4f"+
			"&current=temperature_2m,relative_humidity_2m,apparent_temperature,is_day,precipitation,weather_code,cloud_cover,wind_speed_10m,wind_direction_10m,wind_gusts_10m,uv_index"+
			"&hourly=temperature_2m,weather_code,precipitation_probability,is_day"+
			"&daily=weather_code,temperature_2m_max,temperature_2m_min,sunrise,sunset,uv_index_max,precipitation_probability_max"+
			"&timezone=auto&forecast_days=7",
		c.baseURL, lat, lon,
	)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetching weather: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API error: %s", resp.Status)
	}

	var result WeatherResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}

	// Parse current weather
	current := &domain.Weather{
		Temperature:   result.Current.Temperature2m,
		FeelsLike:     result.Current.ApparentTemp,
		Humidity:      result.Current.RelativeHumidity,
		Precipitation: result.Current.Precipitation,
		CloudCover:    result.Current.CloudCover,
		WindSpeed:     result.Current.WindSpeed10m,
		WindDirection: result.Current.WindDirection10m,
		WindGusts:     result.Current.WindGusts10m,
		UVIndex:       result.Current.UVIndex,
		Condition:     domain.MapWeatherCode(result.Current.WeatherCode),
		IsDay:         result.Current.IsDay == 1,
		Time:          result.Current.Time,
	}

	// Parse hourly forecasts
	hourly := make([]domain.HourlyForecast, 0, len(result.Hourly.Time))
	for i, timeStr := range result.Hourly.Time {
		t, err := time.Parse("2006-01-02T15:04", timeStr)
		if err != nil {
			continue // Skip malformed entries
		}

		var weatherCode int
		if i < len(result.Hourly.WeatherCode) {
			weatherCode = result.Hourly.WeatherCode[i]
		}

		var temp float64
		if i < len(result.Hourly.Temperature2m) {
			temp = result.Hourly.Temperature2m[i]
		}

		var precipProb int
		if i < len(result.Hourly.PrecipitationProbability) {
			precipProb = result.Hourly.PrecipitationProbability[i]
		}

		var isDay bool
		if i < len(result.Hourly.IsDay) {
			isDay = result.Hourly.IsDay[i] == 1
		}

		hourly = append(hourly, domain.HourlyForecast{
			Time:              t,
			Temperature:       temp,
			Condition:         domain.MapWeatherCode(weatherCode),
			PrecipitationProb: precipProb,
			IsDay:             isDay,
		})
	}

	// Parse daily forecasts
	daily := make([]domain.DailyForecast, 0, len(result.Daily.Time))
	for i, timeStr := range result.Daily.Time {
		date, err := time.Parse("2006-01-02", timeStr)
		if err != nil {
			continue // Skip malformed entries
		}

		var weatherCode int
		if i < len(result.Daily.WeatherCode) {
			weatherCode = result.Daily.WeatherCode[i]
		}

		var tempMax, tempMin float64
		if i < len(result.Daily.Temperature2mMax) {
			tempMax = result.Daily.Temperature2mMax[i]
		}
		if i < len(result.Daily.Temperature2mMin) {
			tempMin = result.Daily.Temperature2mMin[i]
		}

		var sunrise, sunset time.Time
		if i < len(result.Daily.Sunrise) {
			sunrise, _ = time.Parse("2006-01-02T15:04", result.Daily.Sunrise[i])
		}
		if i < len(result.Daily.Sunset) {
			sunset, _ = time.Parse("2006-01-02T15:04", result.Daily.Sunset[i])
		}

		var uvIndexMax float64
		if i < len(result.Daily.UVIndexMax) {
			uvIndexMax = result.Daily.UVIndexMax[i]
		}

		var precipProb int
		if i < len(result.Daily.PrecipitationProbabilityMax) {
			precipProb = result.Daily.PrecipitationProbabilityMax[i]
		}

		daily = append(daily, domain.DailyForecast{
			Date:              date,
			TemperatureMax:    tempMax,
			TemperatureMin:    tempMin,
			Condition:         domain.MapWeatherCode(weatherCode),
			PrecipitationProb: precipProb,
			Sunrise:           sunrise,
			Sunset:            sunset,
			UVIndexMax:        uvIndexMax,
		})
	}

	return &WeatherData{
		Current: current,
		Hourly:  hourly,
		Daily:   daily,
	}, nil
}

// GetCurrent fetches current weather for the given coordinates from Open-Meteo forecast API.
// For backward compatibility, this calls GetWeather and returns just the Current field.
func (c *OpenMeteoClient) GetCurrent(ctx context.Context, lat, lon float64) (*domain.Weather, error) {
	data, err := c.GetWeather(ctx, lat, lon)
	if err != nil {
		return nil, err
	}
	return data.Current, nil
}
