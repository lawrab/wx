package weather

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/lrabbets/wx/internal/domain"
)

// CurrentWeatherResponse represents the Open-Meteo API response structure.
type CurrentWeatherResponse struct {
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
}

// OpenMeteoClient implements WeatherService using the Open-Meteo UKMO API.
type OpenMeteoClient struct {
	httpClient *http.Client
	baseURL    string
}

// NewOpenMeteoClient creates a new Open-Meteo UKMO weather client.
func NewOpenMeteoClient() *OpenMeteoClient {
	return &OpenMeteoClient{
		httpClient: &http.Client{Timeout: 10 * time.Second},
		baseURL:    "https://api.open-meteo.com/v1",
	}
}

// GetCurrent fetches current weather for the given coordinates from Open-Meteo UKMO API.
func (c *OpenMeteoClient) GetCurrent(ctx context.Context, lat, lon float64) (*domain.Weather, error) {
	url := fmt.Sprintf(
		"%s/ukmo?latitude=%.4f&longitude=%.4f&current=temperature_2m,relative_humidity_2m,apparent_temperature,is_day,precipitation,weather_code,cloud_cover,wind_speed_10m,wind_direction_10m,wind_gusts_10m&timezone=auto",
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

	var result CurrentWeatherResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}

	return &domain.Weather{
		Temperature:   result.Current.Temperature2m,
		FeelsLike:     result.Current.ApparentTemp,
		Humidity:      result.Current.RelativeHumidity,
		Precipitation: result.Current.Precipitation,
		CloudCover:    result.Current.CloudCover,
		WindSpeed:     result.Current.WindSpeed10m,
		WindDirection: result.Current.WindDirection10m,
		WindGusts:     result.Current.WindGusts10m,
		Condition:     domain.MapWeatherCode(result.Current.WeatherCode),
		IsDay:         result.Current.IsDay == 1,
		Time:          result.Current.Time,
	}, nil
}
