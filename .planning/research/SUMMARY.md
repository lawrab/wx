# Project Research Summary

**Project:** wx - CLI weather app with animated ASCII art for Linux
**Domain:** Terminal User Interface (TUI) / Weather Data Application
**Researched:** 2026-01-18
**Confidence:** HIGH

## Executive Summary

wx is a CLI weather application that combines practical weather information with animated ASCII weather scenes. The 2025 Go ecosystem provides mature tooling for this: the **Charmbracelet stack** (Bubbletea + Lipgloss + Harmonica) dominates terminal animation, while **Open-Meteo with UKMO data** offers the best free weather API for UK accuracy (Met Office's 2km resolution) without requiring API keys. The combination of Cobra for CLI structure and Bubbletea for interactive mode is the established pattern in modern Go CLI development.

The core differentiator is animated weather visualization. While tools like wttr.in (27M queries/day) and wego provide static ASCII weather icons, only the abandoned Perl-based WeatherSpect attempted animation. wx can fill this gap by combining WeatherSpect's visual appeal with practical weather information display. The key technical challenges are terminal animation flickering (addressed via synchronized output and buffered frames) and ensuring compatibility across terminal environments (tmux, SSH, various emulators).

Primary risks center on terminal animation quality and API reliability. Animation flickering was severe enough that Claude Code rewrote their entire terminal rendering system to address it. The recommended mitigation is using Bubbletea's framerate-based renderer with synchronized output detection and graceful fallback to static mode. For weather data, avoid the retired Met Office DataPoint API (March 2025) - use Open-Meteo exclusively, which wraps UKMO data with generous rate limits (10K/day free) and no API key friction.

## Key Findings

### Recommended Stack

The Go ecosystem has clear winners for each component. Cobra + Bubbletea is the dominant pattern for CLIs with interactive modes (used by gh, kubectl, and Charm's own tools). Koanf replaces Viper as the recommended config library - it is 313% smaller and avoids Viper's key-lowercasing issues.

**Core technologies:**
- **Cobra v1.10.2**: CLI structure, commands, flags, help generation - industry standard
- **Bubbletea v1.3.10**: TUI framework with Elm Architecture for animation loop - 9,310+ packages import it
- **Lipgloss v1.1.0**: Terminal styling (colors, borders, layout) - part of Charmbracelet ecosystem
- **Harmonica v0.2.0**: Physics-based spring animations for natural motion (rain drift, etc.)
- **Koanf v2.3.0**: Layered config management - modular, doesn't lowercase keys
- **Open-Meteo UKMO API**: UK weather with 2km resolution, 10K calls/day free, no API key

**Anti-recommendations:**
- Do NOT use termbox-go (deprecated) or Viper (bloated)
- Do NOT use Met Office DataPoint API (retired March 2025)
- Do NOT use raw ANSI escape codes (use lipgloss/termenv for cross-terminal compatibility)

### Expected Features

**Must have (table stakes):**
- Current conditions display (temperature, conditions, humidity, wind)
- Location specification (city name, coordinates)
- Automatic IP geolocation with config override
- Temperature units toggle (metric/imperial)
- Multi-day forecast (3-day minimum)
- ASCII weather representation
- Configuration file (~/.config/wx/config.yaml)
- Non-interactive mode for scripts

**Should have (differentiators):**
- Animated ASCII weather scenes (rain falling, clouds moving, snow drifting)
- Interactive mode with keyboard navigation (hourly/daily scrolling)
- Beautiful terminal output (color themes, polished layout)
- Live/watch mode for continuous updates

**Defer (v2+):**
- Saved locations (named location switching)
- Offline caching with staleness indicators
- JSON output mode for scripting
- Shell prompt integration (one-liner format)
- Additional weather providers

### Architecture Approach

The architecture follows the Elm Architecture pattern inherent to Bubbletea: Model-Update-View with unidirectional data flow. Services are isolated behind interfaces to enable testing and potential API swapping. Animation uses tick-based rendering at 30 FPS (sufficient for weather effects), with scenes modeled as immutable state that returns new state on each Update() call.

**Major components:**
1. **Weather Service Layer** - API client abstraction, returns domain types only
2. **Location Service Layer** - IP geolocation, saved locations, config overrides
3. **Animation Engine** - Scene interface with per-condition implementations (RainScene, SnowScene, etc.)
4. **TUI Layer** - Bubbletea model, orchestrates services and rendering
5. **CLI Entry Layer** - Cobra commands, mode routing (interactive vs non-interactive)

### Critical Pitfalls

1. **Terminal flickering** - Use synchronized output (DECSET 2026), buffer complete frames, detect terminal capability and fall back gracefully. Claude Code reduced flickering 85% with similar approach.

2. **Met Office DataPoint retirement** - API retired March 2025. Use Open-Meteo UKMO integration exclusively (same underlying data, better free tier).

3. **IP geolocation inaccuracy** - Only ~80% city-level accuracy, worse with VPNs. Always support manual location override; display detected location prominently.

4. **Rate limiting** - Cache responses (weather data valid 10-60 minutes). Never query on keystrokes. Implement exponential backoff.

5. **Unicode character compatibility** - Different terminals use different encodings. Provide ASCII-only fallback mode; test on xterm, Windows Terminal, macOS Terminal.

## Implications for Roadmap

Based on research, suggested phase structure:

### Phase 1: Core Foundation

**Rationale:** Domain types and weather fetching are foundation for everything else. Location must work without IP geolocation as fallback. Establishes testable core before UI complexity.

**Delivers:**
- Domain types (Weather, Location, Condition enums)
- Open-Meteo UKMO API client with caching
- IP geolocation with manual override support
- Basic terminal output (non-interactive mode)
- Configuration file loading (Koanf)

**Addresses:** Current conditions, location specification, auto-detection, config file, non-interactive mode

**Avoids:** API retirement (uses Open-Meteo), rate limiting (implements caching), IP inaccuracy (manual override)

### Phase 2: Static ASCII Display

**Rationale:** Proves visual concept before adding animation complexity. Creates scene abstractions that animation will extend.

**Delivers:**
- ASCII weather icons for each condition
- Multi-day forecast display
- Temperature units toggle
- Polished terminal output with Lipgloss styling
- Scene interface (static first)

**Addresses:** ASCII representation, multi-day forecast, units toggle

**Avoids:** Unicode compatibility (build ASCII fallback now)

### Phase 3: Animation Engine

**Rationale:** Core differentiator. Requires scenes to exist (Phase 2). Animation is the highest-complexity work; needs dedicated focus.

**Delivers:**
- Particle system for rain/snow
- Per-condition animated scenes
- 30 FPS tick-based animation loop
- Synchronized output detection and fallback
- Frame buffering to prevent flicker

**Uses:** Bubbletea tick system, Harmonica for physics-based motion

**Implements:** Animation Engine component

**Avoids:** Flickering (synchronized output, buffered frames)

### Phase 4: Interactive TUI

**Rationale:** Builds on animation engine. Adds keyboard input, state management, mode switching.

**Delivers:**
- Full Bubbletea interactive mode
- Keyboard navigation (hourly/daily scrolling)
- Terminal resize handling
- TTY detection and mode switching
- Live/watch mode

**Implements:** TUI Layer, CLI Entry Layer integration

**Avoids:** Resize crashes (Bubbletea handles SIGWINCH), TTY requirements (non-interactive fallback)

### Phase 5: Polish and Distribution

**Rationale:** Optimization and packaging after core features complete.

**Delivers:**
- Performance optimization (strings.Builder, adaptive FPS)
- Cross-platform testing (tmux, SSH, various terminals)
- Binary builds with stripped debug info
- Installation instructions
- Error handling polish

**Avoids:** Binary size bloat (strip debug info), CGO issues (CGO_ENABLED=0)

### Phase Ordering Rationale

- **Domain first:** All other code depends on Weather and Location types
- **API before display:** Cannot render without data
- **Static before animated:** Validates visual concept; creates abstractions animation extends
- **Animation before TUI:** Animation is the differentiator; TUI wraps completed animation engine
- **Distribution last:** Polish after core functionality proven

### Research Flags

Phases likely needing deeper research during planning:
- **Phase 3 (Animation):** Terminal capability detection nuances, flicker prevention techniques for specific terminals, frame rate tuning
- **Phase 4 (Interactive TUI):** Keyboard binding conventions, state management patterns for complex navigation

Phases with standard patterns (skip research-phase):
- **Phase 1 (Foundation):** Well-documented APIs, established Go patterns
- **Phase 2 (Static ASCII):** Existing art from wego/wttr.in to reference
- **Phase 5 (Distribution):** Standard GoReleaser patterns

## Confidence Assessment

| Area | Confidence | Notes |
|------|------------|-------|
| Stack | HIGH | Official docs verified, versions checked, ecosystem analysis current |
| Features | HIGH | Analyzed 8+ existing tools with official repositories |
| Architecture | HIGH | Based on Bubbletea official docs and established Go patterns |
| Pitfalls | HIGH | Multiple sources per pitfall, recent issues verified (2025 data) |

**Overall confidence:** HIGH

### Gaps to Address

- **Animation frame rate tuning:** Research suggests 30 FPS is sufficient, but may need per-condition adjustment during implementation
- **Terminal capability matrix:** Which terminals support synchronized output needs empirical testing
- **Weather condition mapping:** Open-Meteo weather codes to visual conditions needs mapping table (during Phase 2)

## Sources

### Primary (HIGH confidence)
- [Bubbletea GitHub](https://github.com/charmbracelet/bubbletea) - Animation patterns, Elm Architecture
- [Open-Meteo UKMO API](https://open-meteo.com/en/docs/ukmo-api) - UK weather data
- [Met Office DataPoint Retirement FAQs](https://www.metoffice.gov.uk/services/data/datapoint/datapoint-retirement-faqs) - API status
- [Cobra GitHub](https://github.com/spf13/cobra) - CLI patterns
- [Koanf GitHub](https://github.com/knadh/koanf) - Config management

### Secondary (MEDIUM confidence)
- [wttr.in GitHub](https://github.com/chubin/wttr.in) - Feature expectations, usage patterns
- [wego GitHub](https://github.com/schachmat/wego) - ASCII art reference
- [Building Bubbletea Programs](https://leg100.github.io/en/posts/building-bubbletea-programs/) - Best practices
- [WeatherSpect](https://github.com/AnotherFoxGuy/weatherspect) - Animation concept validation

### Tertiary (LOW confidence)
- [Claude Code Terminal Flickering](https://www.threads.com/@boris_cherny/post/DSZbZatiIvJ) - Flicker mitigation (single source, but detailed)
- [IP Geolocation 2025](https://myipdoctor.com/blog/ip-geolocation-accuracy-2025-how-precise-is-location-tracking/) - Accuracy stats

---
*Research completed: 2026-01-18*
*Ready for roadmap: yes*
