# Phase 1: Foundation - Research

**Researched:** 2026-01-18
**Domain:** CLI weather app foundation - API integration, geolocation, config, CLI structure
**Confidence:** HIGH

## Summary

Phase 1 establishes the core foundation for `wx`: fetching weather data, detecting/specifying location, loading config, and providing non-interactive output. This research covers the specific implementation details for each requirement (LOC-01, LOC-02, LOC-03, OUT-01).

The implementation uses:
- **Open-Meteo UKMO API** for UK-optimized weather data (free, no API key)
- **Open-Meteo Geocoding API** for city name resolution (free, no API key)
- **ip-api.com** for IP-based geolocation fallback (free for non-commercial, HTTP only)
- **Cobra** for CLI structure and flag handling
- **Koanf + adrg/xdg** for XDG-compliant TOML config

**Primary recommendation:** Start with the weather and location services as pure Go packages, then wire them into Cobra. Use TOML for config (human-readable, widely used in CLI tools).

## Standard Stack

### Core

| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| `github.com/spf13/cobra` | v1.10.2 | CLI framework, flags, commands | Industry standard, used by kubectl, gh CLI |
| `github.com/knadh/koanf/v2` | v2.3.0 | Config loading | Lightweight, modular, no Viper bloat |
| `github.com/adrg/xdg` | latest | XDG path resolution | Cross-platform, spec-compliant |
| `net/http` | stdlib | HTTP client | Simple API calls, no external deps |

### Supporting

| Library | Version | Purpose | When to Use |
|---------|---------|---------|-------------|
| `github.com/knadh/koanf/parsers/toml` | latest | TOML parsing | Config file parsing |
| `github.com/knadh/koanf/providers/file` | latest | File loading | Load config from disk |
| `github.com/knadh/koanf/providers/confmap` | latest | Default values | Set defaults before file load |

### Alternatives Considered

| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| Koanf | Viper | Viper is bloated, lowercases keys |
| TOML | YAML | YAML is fine, TOML more common for CLI config |
| ip-api.com | ipinfo.io | ipinfo.io only returns country in free tier now |

**Installation:**
```bash
# Core
go get github.com/spf13/cobra@v1.10.2
go get github.com/knadh/koanf/v2@v2.3.0
go get github.com/adrg/xdg

# Koanf parsers/providers
go get github.com/knadh/koanf/parsers/toml
go get github.com/knadh/koanf/providers/file
go get github.com/knadh/koanf/providers/confmap
```

## Architecture Patterns

### Recommended Project Structure
```
wx/
├── cmd/
│   └── wx/
│       └── main.go              # Entry point (thin, just calls cli.Execute())
├── internal/
│   ├── cli/
│   │   └── root.go              # Cobra root command, flags
│   ├── config/
│   │   └── config.go            # Koanf setup, load/save config
│   ├── location/
│   │   ├── service.go           # LocationService interface
│   │   ├── geoip.go             # IP geolocation (ip-api.com)
│   │   └── geocode.go           # City name geocoding (Open-Meteo)
│   ├── weather/
│   │   ├── service.go           # WeatherService interface
│   │   └── openmeteo.go         # Open-Meteo UKMO client
│   └── domain/
│       ├── weather.go           # Weather types
│       └── location.go          # Location types
├── go.mod
└── go.sum
```

### Pattern 1: Service Interface Pattern
**What:** Define interfaces for external services, implement concretely
**When to use:** Always for API clients (enables testing, swapping providers)
**Example:**
```go
// internal/weather/service.go
type WeatherService interface {
    GetCurrent(ctx context.Context, lat, lon float64) (*domain.Weather, error)
}

// internal/weather/openmeteo.go
type OpenMeteoClient struct {
    httpClient *http.Client
    baseURL    string
}

func NewOpenMeteoClient() *OpenMeteoClient {
    return &OpenMeteoClient{
        httpClient: &http.Client{Timeout: 10 * time.Second},
        baseURL:    "https://api.open-meteo.com/v1",
    }
}

func (c *OpenMeteoClient) GetCurrent(ctx context.Context, lat, lon float64) (*domain.Weather, error) {
    // Implementation
}
```

### Pattern 2: Cobra RunE Pattern
**What:** Use RunE (not Run) to return errors properly
**When to use:** All Cobra commands
**Example:**
```go
// internal/cli/root.go
var rootCmd = &cobra.Command{
    Use:   "wx [location]",
    Short: "Beautiful weather in your terminal",
    RunE: func(cmd *cobra.Command, args []string) error {
        // Handle --location flag or positional arg
        var location string
        if loc, _ := cmd.Flags().GetString("location"); loc != "" {
            location = loc
        } else if len(args) > 0 {
            location = args[0]
        }

        // Get weather and print
        return runWeather(cmd.Context(), location)
    },
}

func init() {
    rootCmd.Flags().StringP("location", "l", "", "Location (city name or lat,lon)")
}

func Execute() error {
    return rootCmd.Execute()
}
```

### Pattern 3: Config Loading Chain
**What:** Load defaults -> file -> env -> flags (later values override earlier)
**When to use:** Configuration initialization
**Example:**
```go
// internal/config/config.go
import (
    "github.com/adrg/xdg"
    "github.com/knadh/koanf/v2"
    "github.com/knadh/koanf/parsers/toml"
    "github.com/knadh/koanf/providers/confmap"
    "github.com/knadh/koanf/providers/file"
)

type Config struct {
    Location struct {
        Latitude  float64 `koanf:"latitude"`
        Longitude float64 `koanf:"longitude"`
        Name      string  `koanf:"name"`
    } `koanf:"location"`
    Units string `koanf:"units"` // "metric" or "imperial"
}

func Load() (*Config, error) {
    k := koanf.New(".")

    // 1. Load defaults
    k.Load(confmap.Provider(map[string]interface{}{
        "units": "metric",
    }, "."), nil)

    // 2. Load config file (if exists)
    configPath, err := xdg.ConfigFile("wx/config.toml")
    if err == nil {
        // Ignore error if file doesn't exist
        k.Load(file.Provider(configPath), toml.Parser())
    }

    // 3. Unmarshal to struct
    var cfg Config
    if err := k.Unmarshal("", &cfg); err != nil {
        return nil, err
    }

    return &cfg, nil
}
```

### Anti-Patterns to Avoid
- **Global state for config:** Use dependency injection, pass config to services
- **Hardcoded URLs:** Define base URLs as constants, allow override via config
- **Ignoring errors:** Always check and propagate errors (use `RunE` not `Run`)
- **Synchronous API calls in main:** Use context with timeout

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| XDG path resolution | Manual `~/.config` handling | `github.com/adrg/xdg` | Cross-platform, handles env vars correctly |
| CLI flag parsing | Manual flag.Parse() | Cobra's pflag integration | POSIX-compliant, help generation |
| Config merging | Custom map merge | Koanf's Load chain | Handles deep merge, type conversion |
| HTTP timeout | Bare http.Get() | http.Client with Timeout | Prevents hanging on slow APIs |
| JSON unmarshaling | Manual field mapping | encoding/json with struct tags | Handles types, errors properly |

**Key insight:** The Go ecosystem has solved these problems well. Focus effort on weather display logic, not infrastructure.

## Common Pitfalls

### Pitfall 1: IP Geolocation via HTTPS
**What goes wrong:** Using HTTPS with ip-api.com fails or requires paid tier
**Why it happens:** Free tier only supports HTTP
**How to avoid:** Use `http://ip-api.com/json/` (HTTP), or use a different service if HTTPS required
**Warning signs:** TLS errors, connection refused

### Pitfall 2: Rate Limiting
**What goes wrong:** API returns 429, app breaks
**Why it happens:** Too many requests, especially during development
**How to avoid:**
- ip-api.com: 45 requests/minute max
- Open-Meteo: 10,000/day (generous but respect it)
- Cache responses locally (weather is valid 10-15 min)
**Warning signs:** HTTP 429 responses, `X-Rl` header showing 0

### Pitfall 3: Missing Config Directory
**What goes wrong:** First-run fails to write config
**Why it happens:** `~/.config/wx/` doesn't exist
**How to avoid:** Use `xdg.ConfigFile()` which creates parent directories, or explicitly create with `os.MkdirAll()`
**Warning signs:** "no such file or directory" errors

### Pitfall 4: Empty Geocoding Results
**What goes wrong:** User types "London" and gets no results or wrong city
**Why it happens:** API returns multiple matches, taking wrong one
**How to avoid:**
- Show user the resolved location name
- Support `--location "London, UK"` for disambiguation
- Consider country code filtering
**Warning signs:** Wrong weather for user's actual location

### Pitfall 5: Non-TTY Execution
**What goes wrong:** App hangs or crashes when piped
**Why it happens:** Assuming interactive terminal
**How to avoid:** For Phase 1, just output text and exit. Check `os.Stdout.Stat()` for CharDevice mode.
**Warning signs:** Hanging when running `wx | cat`

## Code Examples

### Open-Meteo UKMO Current Weather Request
```go
// Source: https://open-meteo.com/en/docs/ukmo-api
// Endpoint: GET https://api.open-meteo.com/v1/ukmo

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
        Temperature2m string `json:"temperature_2m"`
        WindSpeed10m  string `json:"wind_speed_10m"`
        // etc.
    } `json:"current_units"`
}

func (c *OpenMeteoClient) GetCurrent(ctx context.Context, lat, lon float64) (*domain.Weather, error) {
    url := fmt.Sprintf(
        "%s/ukmo?latitude=%.4f&longitude=%.4f&current=temperature_2m,relative_humidity_2m,apparent_temperature,is_day,precipitation,weather_code,cloud_cover,wind_speed_10m,wind_direction_10m,wind_gusts_10m&timezone=auto",
        c.baseURL, lat, lon,
    )

    req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
    if err != nil {
        return nil, err
    }

    resp, err := c.httpClient.Do(req)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK {
        return nil, fmt.Errorf("API error: %s", resp.Status)
    }

    var result CurrentWeatherResponse
    if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
        return nil, err
    }

    return &domain.Weather{
        Temperature:     result.Current.Temperature2m,
        FeelsLike:       result.Current.ApparentTemp,
        Humidity:        result.Current.RelativeHumidity,
        Precipitation:   result.Current.Precipitation,
        CloudCover:      result.Current.CloudCover,
        WindSpeed:       result.Current.WindSpeed10m,
        WindDirection:   result.Current.WindDirection10m,
        Condition:       mapWeatherCode(result.Current.WeatherCode),
        IsDay:           result.Current.IsDay == 1,
        Time:            result.Current.Time,
    }, nil
}
```

### IP Geolocation (ip-api.com)
```go
// Source: https://ip-api.com/docs/api:json
// Endpoint: GET http://ip-api.com/json/
// Note: HTTP only for free tier, 45 requests/minute limit

type IPAPIResponse struct {
    Status      string  `json:"status"` // "success" or "fail"
    Message     string  `json:"message"` // error message if fail
    Country     string  `json:"country"`
    CountryCode string  `json:"countryCode"`
    Region      string  `json:"region"`
    City        string  `json:"city"`
    Lat         float64 `json:"lat"`
    Lon         float64 `json:"lon"`
    Timezone    string  `json:"timezone"`
}

func (s *GeoIPService) DetectLocation(ctx context.Context) (*domain.Location, error) {
    req, err := http.NewRequestWithContext(ctx, "GET", "http://ip-api.com/json/", nil)
    if err != nil {
        return nil, err
    }

    resp, err := s.httpClient.Do(req)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()

    // Check rate limit headers
    if resp.StatusCode == http.StatusTooManyRequests {
        return nil, fmt.Errorf("rate limited, retry after %s seconds", resp.Header.Get("X-Ttl"))
    }

    var result IPAPIResponse
    if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
        return nil, err
    }

    if result.Status != "success" {
        return nil, fmt.Errorf("geolocation failed: %s", result.Message)
    }

    return &domain.Location{
        Latitude:  result.Lat,
        Longitude: result.Lon,
        City:      result.City,
        Country:   result.Country,
    }, nil
}
```

### Open-Meteo Geocoding (City Name to Coordinates)
```go
// Source: https://open-meteo.com/en/docs/geocoding-api
// Endpoint: GET https://geocoding-api.open-meteo.com/v1/search

type GeocodingResponse struct {
    Results []struct {
        ID          int     `json:"id"`
        Name        string  `json:"name"`
        Latitude    float64 `json:"latitude"`
        Longitude   float64 `json:"longitude"`
        Elevation   float64 `json:"elevation"`
        Timezone    string  `json:"timezone"`
        CountryCode string  `json:"country_code"`
        Country     string  `json:"country"`
        Admin1      string  `json:"admin1"` // State/region
        Population  int     `json:"population"`
    } `json:"results"`
}

func (s *GeocodeService) Geocode(ctx context.Context, query string) (*domain.Location, error) {
    url := fmt.Sprintf(
        "https://geocoding-api.open-meteo.com/v1/search?name=%s&count=5&language=en",
        url.QueryEscape(query),
    )

    req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
    if err != nil {
        return nil, err
    }

    resp, err := s.httpClient.Do(req)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()

    var result GeocodingResponse
    if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
        return nil, err
    }

    if len(result.Results) == 0 {
        return nil, fmt.Errorf("location not found: %s", query)
    }

    // Take first result (highest relevance)
    r := result.Results[0]
    return &domain.Location{
        Latitude:  r.Latitude,
        Longitude: r.Longitude,
        City:      r.Name,
        Country:   r.Country,
        Admin1:    r.Admin1, // For disambiguation display
    }, nil
}
```

### Config File Format (TOML)
```toml
# ~/.config/wx/config.toml

[location]
# Override IP geolocation with specific location
# Uncomment to use:
# latitude = 51.5074
# longitude = -0.1278
# name = "London"

# Units: "metric" or "imperial"
units = "metric"
```

### WMO Weather Code Mapping
```go
// Source: https://gist.github.com/stellasphere/9490c195ed2b53c707087c8c2db4ec0c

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

// WMO Weather Code to Condition mapping
func mapWeatherCode(code int) Condition {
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

// Human-readable descriptions
var conditionDescriptions = map[int]string{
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
```

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| Met Office DataPoint | Open-Meteo UKMO | Dec 2025 | DataPoint retired, must use Open-Meteo |
| Viper for config | Koanf | 2023+ | Lighter, no key lowercasing |
| Global config variable | Dependency injection | Always better | Testable, explicit |
| Manual XDG paths | adrg/xdg | Stable | Cross-platform correct |

**Deprecated/outdated:**
- Met Office DataPoint API: **Retired December 2025** - do not use
- ipinfo.io free tier: Now only returns country, not city coordinates

## Open Questions

1. **Coordinate format for --location flag**
   - What we know: Need to support both "London" and "51.5,-0.1"
   - What's unclear: Best parsing strategy (comma vs space separator)
   - Recommendation: Support `--location "51.5,-0.1"` (comma-separated) and detect by presence of comma

2. **Error output format**
   - What we know: Non-interactive mode should exit cleanly
   - What's unclear: Should errors go to stderr with exit code 1?
   - Recommendation: Yes, use `fmt.Fprintf(os.Stderr, ...)` and `os.Exit(1)` for errors

## API Reference Summary

### Open-Meteo UKMO Weather API
- **Endpoint:** `https://api.open-meteo.com/v1/ukmo`
- **Rate limit:** 10,000 calls/day (free tier)
- **Auth:** None required
- **Key params:** `latitude`, `longitude`, `current=<variables>`, `timezone=auto`

### Open-Meteo Geocoding API
- **Endpoint:** `https://geocoding-api.open-meteo.com/v1/search`
- **Rate limit:** Not specified (generous)
- **Auth:** None required
- **Key params:** `name=<query>`, `count=<1-100>`, `language=en`

### ip-api.com Geolocation
- **Endpoint:** `http://ip-api.com/json/` (HTTP only!)
- **Rate limit:** 45 requests/minute
- **Auth:** None required
- **Response:** JSON with `lat`, `lon`, `city`, `country`

## Sources

### Primary (HIGH confidence)
- [Open-Meteo Weather API Docs](https://open-meteo.com/en/docs) - Current weather parameters, response format
- [Open-Meteo UKMO API](https://open-meteo.com/en/docs/ukmo-api) - UK-specific endpoint
- [Open-Meteo Geocoding API](https://open-meteo.com/en/docs/geocoding-api) - City name resolution
- [ip-api.com Documentation](https://ip-api.com/docs/api:json) - Geolocation API
- [Cobra GitHub](https://github.com/spf13/cobra) - CLI framework (v1.10.2)
- [Koanf GitHub](https://github.com/knadh/koanf) - Config management (v2.3.0)
- [adrg/xdg GitHub](https://github.com/adrg/xdg) - XDG path resolution
- [WMO Weather Codes Gist](https://gist.github.com/stellasphere/9490c195ed2b53c707087c8c2db4ec0c) - Code definitions

### Secondary (MEDIUM confidence)
- [Koanf pkg.go.dev](https://pkg.go.dev/github.com/knadh/koanf/v2) - API reference
- [Go Project Structure](https://github.com/golang-standards/project-layout) - cmd/internal pattern
- [Cobra User Guide](https://github.com/spf13/cobra/blob/main/site/content/user_guide.md) - RunE pattern

### Tertiary (LOW confidence)
- [Bytesizego CLI Structure](https://www.bytesizego.com/blog/structure-go-cli-app) - Community patterns

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH - All libraries verified via official sources
- Architecture: HIGH - Standard Go patterns, verified with official docs
- API details: HIGH - Fetched directly from official documentation
- Pitfalls: HIGH - Documented in existing PITFALLS.md and verified

**Research date:** 2026-01-18
**Valid until:** 2026-02-18 (30 days - APIs stable, Open-Meteo well-established)
