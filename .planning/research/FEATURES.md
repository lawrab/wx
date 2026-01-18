# Features Research: wx

**Domain:** CLI weather application for Linux
**Researched:** 2026-01-18
**Confidence:** HIGH (based on analysis of 8+ existing tools with official documentation)

## Existing Tools Analysis

### wttr.in (Market Leader)
**Repository:** [github.com/chubin/wttr.in](https://github.com/chubin/wttr.in)
**Usage:** 22-27 million queries/day from 180K-215K users (as of October 2025)

**What it does well:**
- Zero installation (`curl wttr.in`)
- Multiple output formats: ANSI terminal, plain text, HTML, PNG, JSON, Prometheus metrics
- Flexible location input: city names, airport codes, GPS coordinates, domain names, landmarks with `~` prefix
- Automatic IP geolocation when no location specified
- Multi-language support (subdomains like `fr.wttr.in`)
- Custom format strings with %-notation for one-liner output
- Moon phase data
- View modes: current only (0), today (1), 3-day forecast (default), narrow mode (n)
- Experimental v2 format with richer data including astronomical info

**What it lacks:**
- No saved locations/favorites
- No offline mode
- No interactive navigation
- Static ASCII art (no animation)
- No severe weather alerts

### wego
**Repository:** [github.com/schachmat/wego](https://github.com/schachmat/wego)

**What it does well:**
- Nice ASCII art weather icons
- 1-7 day forecast range
- Shows felt temperature alongside measured
- Wind speed/direction, visibility, precipitation
- Configuration file (`.wegorc`) for defaults
- Arrow key navigation for hourly forecasts

**What it lacks:**
- Requires API key (WorldWeatherOnline discontinued free tier)
- No automatic location detection
- No saved locations
- Static ASCII (no animation)
- No alerts

### Stormy (2025 newcomer)
**Repository:** [github.com/ashish0kumar/stormy](https://github.com/ashish0kumar/stormy)

**What it does well:**
- Zero-config startup with OpenMeteo (no API key)
- Neofetch-inspired layout (side-by-side ASCII + data)
- Fast performance (0.3s average response, Go-powered)
- XDG-config compliance
- Compact mode option
- Live mode with continuous polling
- TOML configuration

**What it lacks:**
- Limited forecast depth
- No saved locations
- Static ASCII
- No alerts
- Relatively new (less battle-tested)

### rustormy
**Repository:** [github.com/Tairesh/rustormy](https://github.com/Tairesh/rustormy)

**What it does well:**
- Multiple API providers with automatic fallback (7 providers)
- Live mode with configurable polling interval
- JSON output mode for scripting
- Geocoding cache to reduce API calls
- One-line output mode for status bars

**What it lacks:**
- No saved locations
- Static ASCII
- No alerts

### ansiweather
**Repository:** [github.com/fcambus/ansiweather](https://github.com/fcambus/ansiweather)

**What it does well:**
- Pure shell script (no compilation)
- Highly configurable via config file or CLI flags
- Toggle individual data points (wind, humidity, pressure, UV, daylight)
- Up to 7-day forecast

**What it lacks:**
- Minimal ASCII (Unicode symbols only, no scenes)
- No saved locations
- No interactive mode
- No alerts

### WeatherSpect (Animated - Inspiration)
**Repository:** [github.com/AnotherFoxGuy/weatherspect](https://github.com/AnotherFoxGuy/weatherspect)

**What it does well:**
- **Animated** ASCII weather simulation
- Rain, snow, lightning, sleet, hail animations
- Wind affects cloud velocity
- Trees that age, reproduce, and die
- Sun/moon following actual rise/set times
- Creates an immersive "scene" rather than just icons

**What it lacks:**
- Perl dependency with Term::Animation (curses)
- Old codebase
- No forecast data display
- No configuration options
- Entertainment-focused, not information-focused

**Key insight for wx:** WeatherSpect proves animated ASCII weather is compelling but lacks practical weather information. wx can combine animated visuals WITH useful data.

---

## Table Stakes

Features users expect. Missing = product feels incomplete or broken.

| Feature | Why Expected | Complexity | Notes |
|---------|--------------|------------|-------|
| **Current conditions display** | Core purpose of any weather app | Low | Temperature, conditions, humidity, wind |
| **Location specification** | Users in different places need different weather | Low | City name, coordinates |
| **Automatic location detection** | Every modern weather app does this | Medium | IP geolocation, config override |
| **Temperature units** | Users expect their preferred units | Low | Metric/Imperial toggle |
| **Multi-day forecast** | 3-day minimum, 7-day ideal | Low | Standard user expectation |
| **ASCII weather representation** | Defining characteristic of terminal weather apps | Medium | wttr.in, wego set this standard |
| **Configuration file** | Users expect preferences to persist | Low | XDG-compliant config location |
| **Non-interactive mode** | Essential for scripts, status bars | Low | One-shot output and exit |
| **JSON output** | Scriptability is expected for CLI tools | Low | For piping to jq, integration |

---

## Differentiators

Features that would set wx apart from competitors. Not expected, but valued.

| Feature | Value Proposition | Complexity | Notes |
|---------|-------------------|------------|-------|
| **Animated ASCII weather scenes** | wx's core unique value - no competitor does this well with data | High | Rain falling, clouds moving, snow drifting. WeatherSpect proves concept but lacks info display |
| **Interactive mode with navigation** | Better UX than static output | Medium | Arrow keys for hours/days, vim-like bindings |
| **Saved locations** | Quick access to multiple places | Medium | Named locations in config, switch with flag |
| **Beautiful by default** | Most CLI weather tools are functional but plain | Medium | Color themes, clean layout, polish |
| **Hourly forecast navigation** | Drill into specific hours | Medium | wttr.in shows hours but not interactively |
| **Live/watch mode** | Continuous updates without re-running | Low | Like `watch` but prettier, Stormy has basic version |
| **Offline cached data** | Works when network unavailable | Medium | Cache last fetch, show with staleness indicator |
| **Shell prompt integration** | One-liner for PS1/status bars | Low | Minimal output mode with format strings |
| **No API key required** | Reduces friction (Stormy gets this right) | Low | OpenMeteo as default provider |
| **Smooth terminal animations** | 60fps-feeling updates, not choppy | High | Requires careful terminal handling |

---

## Anti-Features

Things to deliberately NOT build. Common traps in this domain.

| Anti-Feature | Why Avoid | What to Do Instead |
|--------------|-----------|-------------------|
| **Weather alerts/notifications** | Scope creep, notification systems are complex, duplicates phone | Focus on display; users have phones for alerts |
| **Multiple weather providers** | Adds complexity, config burden, API key management | Pick one good free provider (OpenMeteo) and do it well |
| **Historical weather data** | Different product category entirely | Focus on current + forecast only |
| **Weather maps/radar** | ASCII maps are illegible, terminal isn't the right medium | Link to web radar if needed, don't recreate |
| **Air quality/pollen data** | Scope creep, different data source | Consider for v2 if demand exists |
| **Desktop notifications** | Terminal app shouldn't spawn desktop notifications | Keep it terminal-native |
| **Cross-platform GUI wrapper** | Dilutes CLI focus, becomes different product | Stay terminal-only |
| **User accounts/sync** | Massive scope increase, privacy concerns | Local config file only |
| **Widget mode for other apps** | Integration complexity | Provide JSON output, let users integrate |
| **Too many configuration options** | Config file becomes intimidating (ansiweather trap) | Good defaults, minimal config surface |

---

## Feature Dependencies

```
Core (Phase 1):
  API Client (OpenMeteo)
    └── Current Weather Display
          └── ASCII Weather Icons (static)
                └── Basic Terminal Output

Location (Phase 1):
  IP Geolocation
    └── Location Display
          └── Config File (location override)

Animation (Phase 2):
  ASCII Weather Icons (static)
    └── Animation Framework
          └── Weather Scene Animations
                ├── Rain Animation
                ├── Snow Animation
                ├── Cloud Animation
                └── Sun/Moon Animation

Interactive Mode (Phase 2):
  Basic Terminal Output
    └── Terminal UI Framework
          └── Keyboard Input Handler
                └── Hourly/Daily Navigation

Forecast (can parallel with animation):
  API Client
    └── Hourly Forecast Data
          └── Multi-day Forecast Data
                └── Forecast Display

Advanced (Phase 3):
  Config File
    └── Saved Locations
          └── Location Switching

  Basic Terminal Output
    └── JSON Output Mode
          └── Shell Integration (one-liner format)
```

---

## Complexity Estimates

| Feature | Complexity | Effort | Notes |
|---------|------------|--------|-------|
| OpenMeteo API client | Low | 1-2 days | Well-documented, no auth |
| Current weather parsing/display | Low | 1 day | Standard JSON parsing |
| Static ASCII weather icons | Medium | 2-3 days | Need to design/find icons for each condition |
| IP geolocation | Low | 0.5 days | Simple API call |
| Config file (XDG) | Low | 1 day | TOML or similar |
| Basic terminal output | Low | 1 day | ANSI colors, formatting |
| Animation framework | High | 1-2 weeks | Terminal animation is tricky (flickering, performance) |
| Weather scene animations | High | 2-3 weeks | Per-condition animations, smooth rendering |
| Interactive mode (TUI) | Medium | 1 week | Keyboard handling, state management |
| Hourly navigation | Medium | 3-4 days | UI for scrolling through hours |
| Multi-day forecast | Low | 1-2 days | API already provides, just display |
| Saved locations | Medium | 2-3 days | Config management, switching logic |
| JSON output | Low | 0.5 days | Serialize internal data |
| One-liner/prompt mode | Low | 1 day | Format string parsing |
| Live/watch mode | Low | 1-2 days | Simple refresh loop |
| Offline cache | Medium | 2-3 days | Persistence, staleness tracking |

---

## MVP Recommendation

**MVP (Phase 1) - Core Weather Display:**
1. Current conditions from OpenMeteo (no API key friction)
2. IP geolocation with config override
3. Static ASCII weather icons
4. 3-day forecast display
5. Metric/Imperial units
6. Config file for preferences

**Phase 2 - The Differentiator:**
1. Animated ASCII weather scenes (rain, snow, clouds, sun)
2. Interactive mode with hourly navigation
3. Beautiful terminal output (colors, layout polish)

**Phase 3 - Power User Features:**
1. Saved locations
2. JSON output for scripting
3. One-liner mode for prompts/status bars
4. Live/watch mode

**Defer to post-launch:**
- Offline caching (nice-to-have, not critical)
- Additional weather providers (only if OpenMeteo proves insufficient)

---

## Sources

### Primary (HIGH confidence)
- [wttr.in GitHub](https://github.com/chubin/wttr.in) - Official repository with comprehensive documentation
- [wego GitHub](https://github.com/schachmat/wego) - Official repository
- [Stormy GitHub](https://github.com/ashish0kumar/stormy) - Official repository
- [rustormy GitHub](https://github.com/Tairesh/rustormy) - Official repository
- [ansiweather GitHub](https://github.com/fcambus/ansiweather) - Official repository
- [Open-Meteo](https://open-meteo.com/) - Official documentation for recommended API
- [WeatherSpect](https://github.com/AnotherFoxGuy/weatherspect) - Animated weather inspiration

### Secondary (MEDIUM confidence)
- [2025 CLI Weather Tools Guide](https://www.blog.brightcoding.dev/2025/12/03/weather-for-your-terminal-the-ultimate-2025-guide-to-cli-weather-tools-stormy-rustormy-more/) - Ecosystem comparison
- [LinuxLinks wego review](https://www.linuxlinks.com/wego-ascii-weather-app-for-the-terminal/) - Feature analysis
- [Terminal Trove](https://terminaltrove.com/) - TUI/CLI tool discovery
