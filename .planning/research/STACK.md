# Stack Research: wx

**Project:** wx - CLI weather app with animated ASCII art for Linux
**Researched:** 2026-01-18
**Overall Confidence:** HIGH

---

## Executive Summary

The 2025 Go CLI ecosystem has a clear winner for terminal UIs with animation: the **Charmbracelet stack** (Bubbletea + Lipgloss + Bubbles + Harmonica). For weather data with UK accuracy, **Open-Meteo with UKMO data** provides the best free option, offering Met Office's high-resolution 2km UKV model through an easy-to-use REST API.

---

## Recommended Stack

### CLI Framework: Cobra + Bubbletea

| Technology | Version | Purpose | Confidence |
|------------|---------|---------|------------|
| `github.com/spf13/cobra` | v1.10.2 | Command parsing, flags, help generation | HIGH |
| `github.com/charmbracelet/bubbletea` | v1.3.10 | Interactive TUI, animation loop | HIGH |

**Rationale:**
- Cobra handles the CLI interface (commands, flags, help text) while Bubbletea manages the interactive/animated display
- This is the dominant pattern in 2025 Go CLI apps - Cobra for structure, Bubbletea for interactivity
- Both are mature, well-maintained, and have excellent documentation
- Used by kubectl, gh CLI, charm tools, and hundreds of production CLIs

**How they work together:**
```go
// Non-interactive: just print weather
wx london

// Interactive: animated display (Bubbletea)
wx --watch london
wx  # (implicit interactive mode)
```

**Source:** [JetBrains Go Ecosystem 2025](https://blog.jetbrains.com/go/2025/11/10/go-language-trends-ecosystem-2025/), [Charming Cobras with Bubbletea](https://elewis.dev/charming-cobras-with-bubbletea-part-1)

---

### Terminal UI / Animation: Charmbracelet Stack

| Technology | Version | Purpose | Confidence |
|------------|---------|---------|------------|
| `github.com/charmbracelet/bubbletea` | v1.3.10 | Core TUI framework, Elm Architecture | HIGH |
| `github.com/charmbracelet/lipgloss` | v1.1.0 | Terminal styling (colors, borders, layout) | HIGH |
| `github.com/charmbracelet/bubbles` | v0.21.0 | Pre-built components (spinners, progress) | HIGH |
| `github.com/charmbracelet/harmonica` | v0.2.0 | Physics-based spring animations | HIGH |
| `github.com/muesli/termenv` | latest | Terminal capability detection | HIGH |

**Rationale:**

Bubbletea is **the** Go TUI framework for 2025. It provides:
- Framerate-based renderer (default 60 FPS, configurable)
- Elm Architecture: Model-Update-View pattern that's easy to test
- Synchronized output for atomic terminal updates
- Mouse support, focus reporting
- 9,310+ packages import it

**Animation approach for wx:**
```go
// Tick-based animation at 60 FPS
func tickCmd() tea.Cmd {
    return tea.Every(time.Second/60, func(t time.Time) tea.Msg {
        return animationTickMsg(t)
    })
}

// Update function handles animation state
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    switch msg := msg.(type) {
    case animationTickMsg:
        m.raindrops = m.advanceRain()
        return m, tickCmd()
    }
    return m, nil
}
```

**Why Harmonica for natural motion:**
- Spring-based physics for smooth, organic movement
- Perfect for rain/snow drift effects
- Supports delta-time for frame-rate independence
- Works directly with Bubbletea's tick system

**Why NOT tcell/termbox:**
- Lower level, more boilerplate
- Bubbletea is built on top of these anyway
- Less community support and examples
- No built-in animation patterns

**Source:** [Bubbletea GitHub](https://github.com/charmbracelet/bubbletea), [Harmonica Examples](https://github.com/charmbracelet/harmonica/blob/master/examples/spring/tui/main.go)

---

### HTTP Client: net/http (stdlib)

| Technology | Version | Purpose | Confidence |
|------------|---------|---------|------------|
| `net/http` | stdlib | HTTP requests | HIGH |

**Rationale:**
- Go's stdlib HTTP client is excellent for straightforward API consumption
- No additional dependencies
- Weather API calls are simple GET requests with JSON responses
- For this use case, resty adds overhead without benefit

**When to reconsider:**
- If retry logic becomes complex, consider `github.com/go-resty/resty/v2` (v2.17.1)
- If circuit breaker patterns needed, consider `github.com/gojek/heimdall`

**Pattern:**
```go
type WeatherClient struct {
    httpClient *http.Client
    baseURL    string
}

func NewWeatherClient() *WeatherClient {
    return &WeatherClient{
        httpClient: &http.Client{
            Timeout: 10 * time.Second,
        },
        baseURL: "https://api.open-meteo.com/v1",
    }
}
```

**Source:** [Go net/http docs](https://pkg.go.dev/net/http), [HTTP Clients Best Practices](https://dev.to/jones_charles_ad50858dbc0/mastering-http-clients-in-go-your-guide-to-the-nethttp-package-2d8b)

---

### Config Management: Koanf

| Technology | Version | Purpose | Confidence |
|------------|---------|---------|------------|
| `github.com/knadh/koanf/v2` | v2.3.0 | Configuration loading | HIGH |

**Rationale:**
- **313% smaller binary** than Viper
- Modular: only import parsers you need (YAML, TOML, etc.)
- No forced lowercase key normalization (Viper's worst feature)
- Clean layered config: defaults -> file -> env -> flags
- No unnecessary dependencies pulled in

**Config file location:** `~/.config/wx/config.yaml`

**Example config structure:**
```yaml
# ~/.config/wx/config.yaml
location:
  # Override IP geolocation
  latitude: 51.5074
  longitude: -0.1278
  name: "London"

display:
  units: metric  # metric | imperial
  animation: true
  fps: 30

api:
  # Optional: use Met Office DataHub instead of Open-Meteo
  provider: open-meteo  # open-meteo | metoffice
  metoffice_api_key: ""  # only if using metoffice
```

**Why NOT Viper:**
- Bloated dependencies (pulls in remote config, consul, etcd support even if unused)
- Silently lowercases all config keys (breaks YAML/TOML specs)
- 27.6k GitHub stars doesn't mean it's better, just older

**Source:** [Koanf vs Viper comparison](https://github.com/knadh/koanf/wiki/Comparison-with-spf13-viper), [Koanf docs](https://pkg.go.dev/github.com/knadh/koanf/v2)

---

### Weather API: Open-Meteo (with UKMO data)

| API | Free Tier | UK Resolution | Update Frequency | Confidence |
|-----|-----------|---------------|------------------|------------|
| **Open-Meteo (UKMO)** | 10k/day | 2km (UKV model) | Hourly | HIGH |
| Met Office DataHub | 360/day | 2km (UKV model) | Hourly | MEDIUM |
| OpenWeatherMap | 1k/day | ~10km | Varies | LOW for UK |

**Recommendation: Open-Meteo with UKMO model**

**Rationale:**

1. **UK Accuracy:** Open-Meteo provides access to Met Office's UKV 2km model - the same high-resolution data that powers Met Office forecasts. The UKV model is particularly good at modeling low-level cloud cover and fog.

2. **Free tier is generous:**
   - 10,000 calls/day
   - 5,000 calls/hour
   - 600 calls/minute
   - No API key required for non-commercial use

3. **Simple REST API:**
   ```
   GET https://api.open-meteo.com/v1/ukmo?latitude=51.5&longitude=-0.1&current=temperature_2m,weather_code&hourly=temperature_2m,precipitation
   ```

4. **All required data available:**
   - Current conditions: temp, humidity, precipitation, wind, weather code
   - Hourly forecast: 48h+ ahead
   - Air quality (separate API endpoint)
   - Sunrise/sunset times

**Caveat (documented):** "UKMO open-data has an additional delay of 4 hours. The forecast is therefore not as accurate as it could be." This is acceptable for a weather display app - users aren't making flight decisions.

**Why NOT Met Office DataHub directly:**
- Only 360 calls/day on free tier (vs 10,000 for Open-Meteo)
- Requires registration and API key management
- More complex authentication
- Same underlying data as Open-Meteo UKMO

**Why NOT OpenWeatherMap:**
- No access to Met Office UKV model
- Less accurate for UK-specific conditions
- 1,000 calls/day limit on free tier

**Source:** [Open-Meteo UKMO API](https://open-meteo.com/en/docs/ukmo-api), [Met Office DataHub Pricing](https://datahub.metoffice.gov.uk/pricing/site-specific), [Open-Meteo Pricing](https://open-meteo.com/en/pricing)

---

### IP Geolocation: ip-api.com

| API | Free Tier | Accuracy | Confidence |
|-----|-----------|----------|------------|
| **ip-api.com** | Unlimited (non-commercial) | City-level | MEDIUM |
| ipinfo.io | Country-only (2025 change) | Country | LOW |
| ipapi.co | Limited | City-level | MEDIUM |

**Rationale:**
- Free for non-commercial use, no API key required
- Returns city, region, country, lat/lon
- JSON response: `http://ip-api.com/json/`
- Sufficient accuracy for weather (we're looking up city-level weather anyway)

**Important:** IP geolocation is inherently approximate (50-75% city accuracy). This is why config file override exists - users can set exact lat/lon for their location.

**Source:** [ip-api.com](https://ip-api.com/), [IP Geolocation API comparison](https://www.iplocate.io/blog/best-ip-geolocation-api)

---

## Complete Installation

```bash
# Initialize module
go mod init github.com/yourusername/wx

# Core framework
go get github.com/spf13/cobra@v1.10.2

# TUI and animation
go get github.com/charmbracelet/bubbletea@v1.3.10
go get github.com/charmbracelet/lipgloss@v1.1.0
go get github.com/charmbracelet/bubbles@v0.21.0
go get github.com/charmbracelet/harmonica@v0.2.0

# Config
go get github.com/knadh/koanf/v2@v2.3.0
go get github.com/knadh/koanf/parsers/yaml@v0.1.0
go get github.com/knadh/koanf/providers/file@v1.1.2

# Optional: if you need better HTTP client features later
# go get github.com/go-resty/resty/v2@v2.17.1
```

---

## Alternatives Considered

| Category | Recommended | Alternative | Why Not |
|----------|-------------|-------------|---------|
| CLI Framework | Cobra | urfave/cli | Less ecosystem, fewer examples |
| TUI Framework | Bubbletea | tcell | Lower-level, more boilerplate |
| TUI Framework | Bubbletea | tview | Widget-focused, not animation-focused |
| Config | Koanf | Viper | Bloated, breaks key casing |
| HTTP | net/http | Resty | Overkill for simple API calls |
| Weather API | Open-Meteo | OpenWeatherMap | Less accurate for UK |
| Weather API | Open-Meteo | Met Office DataHub | Lower free tier limits |

---

## Anti-Recommendations

### DO NOT USE

| Technology | Why Avoid |
|------------|-----------|
| **termbox-go** | Deprecated, use tcell or bubbletea instead |
| **Met Office DataPoint API** | **Retired March 2025** - no longer available |
| **Viper for config** | Bloated, lowercases keys, too many dependencies |
| **Multiple weather APIs simultaneously** | Complexity without benefit; pick one and stick with it |
| **Raw ANSI escape codes** | Use lipgloss/termenv for cross-terminal compatibility |

### AVOID PATTERNS

| Pattern | Problem | Instead |
|---------|---------|---------|
| Global state for animation | Race conditions, hard to test | Bubbletea's Model pattern |
| Polling weather API continuously | Wastes API calls, rate limiting | Cache with TTL (5-15 min) |
| Hardcoded terminal dimensions | Breaks on resize | Use bubbletea's WindowSizeMsg |
| Synchronous API calls in TUI | Blocks rendering | Use tea.Cmd for async |

---

## Confidence Assessment

| Component | Confidence | Reasoning |
|-----------|------------|-----------|
| Cobra | HIGH | Industry standard, verified current version |
| Bubbletea | HIGH | Dominant TUI framework, verified current version |
| Lipgloss/Bubbles | HIGH | Part of Charmbracelet ecosystem, well-maintained |
| Harmonica | HIGH | Purpose-built for Bubbletea animation |
| net/http | HIGH | Stdlib, always correct choice for simple cases |
| Koanf | HIGH | Clear technical superiority over Viper, verified version |
| Open-Meteo | HIGH | Verified API docs, verified free tier limits |
| ip-api.com | MEDIUM | Works, but IP geolocation inherently approximate |

---

## Sources

### Official Documentation
- [Bubbletea GitHub](https://github.com/charmbracelet/bubbletea) - v1.3.10
- [Cobra GitHub](https://github.com/spf13/cobra) - v1.10.2
- [Koanf GitHub](https://github.com/knadh/koanf) - v2.3.0
- [Open-Meteo UKMO API](https://open-meteo.com/en/docs/ukmo-api)
- [Open-Meteo Pricing](https://open-meteo.com/en/pricing)
- [Met Office DataHub](https://datahub.metoffice.gov.uk/)
- [Met Office DataPoint Retirement FAQ](https://www.metoffice.gov.uk/services/data/datapoint/datapoint-retirement-faqs)

### Ecosystem Guides
- [JetBrains Go Ecosystem 2025](https://blog.jetbrains.com/go/2025/11/10/go-language-trends-ecosystem-2025/)
- [Charming Cobras with Bubbletea](https://elewis.dev/charming-cobras-with-bubbletea-part-1)
- [Koanf vs Viper Comparison](https://github.com/knadh/koanf/wiki/Comparison-with-spf13-viper)
- [Bubbletea Tips](https://leg100.github.io/en/posts/building-bubbletea-programs/)

### Prior Art
- [wego](https://github.com/schachmat/wego) - Go terminal weather app (uses OpenWeatherMap)
- [wttr.in](https://github.com/chubin/wttr.in) - Console weather service (wraps wego)
