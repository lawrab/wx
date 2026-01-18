# Phase 2: Static Display - Research

**Researched:** 2026-01-18
**Domain:** Terminal UI rendering, weather data display, Go CLI styling
**Confidence:** HIGH

## Summary

This phase transforms the basic CLI output into a polished terminal weather display with ASCII art, multi-day forecasts, hourly timelines, and proper styling. The research covers three primary domains:

1. **Terminal rendering stack**: Lipgloss is the standard library for Go terminal styling, providing colors, borders, layouts, and adaptive color detection. Terminal width detection requires golang.org/x/term since lipgloss only measures rendered content width.

2. **Open-Meteo API expansion**: The current implementation only fetches current weather. Phase 2 requires daily forecasts (5-7 days with sunrise/sunset, UV index, precipitation probability) and hourly forecasts (24+ hours). All parameters are available via the same `/v1/forecast` endpoint.

3. **ASCII art rendering**: Multi-line ASCII icons for weather conditions should be embedded as string arrays with ANSI color codes. The wego project demonstrates this pattern well. Large ASCII numbers for temperature can use go-figure or be hand-crafted for the specific aesthetic.

**Primary recommendation:** Use lipgloss for all styling/layout, golang.org/x/term for terminal dimensions, expand domain models for forecast data, and embed custom ASCII art with inline ANSI colors for weather icons.

## Standard Stack

The established libraries/tools for this domain:

### Core
| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| [charmbracelet/lipgloss](https://github.com/charmbracelet/lipgloss) | v1.x or v2.x | Terminal styling, colors, borders, layout | De facto standard for Go TUI styling (7600+ imports). CSS-like API, automatic color degradation, adaptive light/dark detection |
| [golang.org/x/term](https://pkg.go.dev/golang.org/x/term) | latest | Terminal size detection | Official Go extended library. Cross-platform (Linux, macOS, Windows) |

### Supporting
| Library | Version | Purpose | When to Use |
|---------|---------|---------|-------------|
| [charmbracelet/lipgloss/table](https://pkg.go.dev/github.com/charmbracelet/lipgloss/table) | (included) | Table rendering | Forecast grids, data tables |
| [common-nighthawk/go-figure](https://github.com/common-nighthawk/go-figure) | latest | ASCII text banners | Large temperature display (optional - may hand-craft instead) |

### Alternatives Considered
| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| lipgloss | fatih/color | lipgloss has layout/border capabilities; fatih/color is simpler but only does colors |
| golang.org/x/term | kopoli/go-terminal-size | x/term is official; third-party libs may have more features but less stability |
| go-figure | mbndr/figlet4go | go-figure has built-in fonts; figlet4go supports external .flf fonts |

**Installation:**
```bash
go get github.com/charmbracelet/lipgloss@latest
go get golang.org/x/term@latest
```

## Architecture Patterns

### Recommended Project Structure
```
internal/
├── display/           # NEW - All rendering logic
│   ├── renderer.go    # Main display orchestration
│   ├── styles.go      # Lipgloss style definitions
│   ├── icons.go       # ASCII art weather icons
│   ├── layout.go      # Layout calculation (columns, width)
│   ├── current.go     # Current weather section
│   ├── hourly.go      # Hourly forecast section
│   ├── daily.go       # Daily forecast section
│   └── units.go       # Unit formatting (temp, wind, etc.)
├── domain/
│   ├── weather.go     # Expand: add Forecast types
│   └── ...
├── weather/
│   └── openmeteo.go   # Expand: add forecast fetching
└── cli/
    └── root.go        # Wire up display renderer
```

### Pattern 1: Separation of Data and Display
**What:** Keep domain models pure (no display logic), render in dedicated display package
**When to use:** Always - this is the clean architecture approach
**Example:**
```go
// domain/forecast.go - pure data
type DailyForecast struct {
    Date              time.Time
    TemperatureMax    float64
    TemperatureMin    float64
    Condition         Condition
    PrecipitationProb int
    Sunrise           time.Time
    Sunset            time.Time
    UVIndexMax        float64
}

// display/daily.go - rendering
func (r *Renderer) RenderDaily(forecasts []domain.DailyForecast) string {
    // lipgloss styling here
}
```

### Pattern 2: Style Definitions in Dedicated File
**What:** Define all lipgloss styles in one file for consistency
**When to use:** Any project using lipgloss
**Example:**
```go
// display/styles.go
package display

import "github.com/charmbracelet/lipgloss"

var (
    // Use AdaptiveColor to respect terminal theme
    titleStyle = lipgloss.NewStyle().
        Bold(true).
        Foreground(lipgloss.AdaptiveColor{Light: "235", Dark: "252"})

    temperatureStyle = lipgloss.NewStyle().
        Bold(true).
        Foreground(lipgloss.AdaptiveColor{Light: "202", Dark: "214"})

    boxStyle = lipgloss.NewStyle().
        Border(lipgloss.RoundedBorder()).
        BorderForeground(lipgloss.AdaptiveColor{Light: "240", Dark: "250"}).
        Padding(1, 2)
)
```

### Pattern 3: Adaptive Layout Based on Terminal Width
**What:** Detect terminal width and adjust layout (single vs two-column)
**When to use:** When supporting various terminal sizes
**Example:**
```go
// display/layout.go
import "golang.org/x/term"

func getTerminalWidth() int {
    width, _, err := term.GetSize(int(os.Stdout.Fd()))
    if err != nil {
        return 80 // sensible default
    }
    return width
}

func (r *Renderer) selectLayout(width int) LayoutMode {
    if width >= 100 {  // breakpoint decision
        return TwoColumn
    }
    return SingleColumn
}
```

### Pattern 4: ASCII Art Icons as String Arrays
**What:** Store weather icons as 5-line string slices with embedded ANSI colors
**When to use:** Weather icon display
**Example:**
```go
// display/icons.go
var weatherIcons = map[domain.Condition][]string{
    domain.ConditionClear: {
        "    \\   /    ",
        "     .-.     ",
        "  \u2500 (   ) \u2500  ",
        "     `-'     ",
        "    /   \\    ",
    },
    domain.ConditionRain: {
        "     .-.     ",
        "    (   ).   ",
        "   (___(__)  ",
        "   \u2019\u2018\u2019\u2018\u2019\u2018   ",
        "   \u2019\u2018\u2019\u2018\u2019\u2018   ",
    },
}
```

### Anti-Patterns to Avoid
- **Mixing display logic with data models:** Don't add `String()` or `Render()` methods to domain types
- **Hardcoding terminal width:** Always detect dynamically or use sensible defaults
- **Ignoring color profiles:** Don't use TrueColor hex without letting lipgloss degrade gracefully
- **Global styles without adaptive colors:** Always use `AdaptiveColor` to respect user's terminal theme

## Don't Hand-Roll

Problems that look simple but have existing solutions:

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| Terminal colors | Raw ANSI escape sequences | lipgloss.Color / lipgloss.Style | lipgloss auto-degrades colors, handles light/dark |
| Text alignment/padding | Manual string padding | lipgloss.Style.Padding/Width/Align | lipgloss handles wide characters (emoji, CJK) correctly |
| Border/box rendering | Unicode char concatenation | lipgloss.Style.Border | lipgloss has pre-built borders, handles corners |
| Table layout | Manual spacing | lipgloss/table package | Handles column widths, alignment, styling |
| Terminal size | Manual syscall/ioctl | golang.org/x/term.GetSize | Cross-platform, handles edge cases |
| Color profile detection | env var parsing | lipgloss.ColorProfile() | Automatic detection of terminal capabilities |
| Light/dark detection | background color heuristics | lipgloss.HasDarkBackground() | Built-in detection |
| Unit conversion math | Formula implementation | Simple functions in units.go | Keep formulas in one place, test once |

**Key insight:** Lipgloss handles the hardest parts of terminal rendering - ANSI code generation, wide character width calculation, and color degradation. Hand-rolling these leads to subtle bugs with non-ASCII text and terminals with limited color support.

## Common Pitfalls

### Pitfall 1: Using lipgloss.Width() for Terminal Size
**What goes wrong:** `lipgloss.Width(str)` measures rendered content width, not terminal width
**Why it happens:** Name confusion - seems like it should return terminal width
**How to avoid:** Use `term.GetSize(int(os.Stdout.Fd()))` for terminal dimensions
**Warning signs:** Layout breaks on different terminal sizes

### Pitfall 2: Ignoring Color Profile Degradation
**What goes wrong:** Colors look wrong or display as escape sequences in limited terminals
**Why it happens:** Using TrueColor hex values without letting lipgloss degrade
**How to avoid:** Use `lipgloss.Color("#hex")` (auto-degrades) or `lipgloss.CompleteColor{}` for explicit fallbacks
**Warning signs:** Testing only in full-color terminals like iTerm2

### Pitfall 3: Hardcoding Layout Widths
**What goes wrong:** Layout breaks in terminals narrower/wider than expected
**Why it happens:** Testing in one terminal size only
**How to avoid:** Calculate layouts based on detected terminal width
**Warning signs:** Content truncation or excessive whitespace

### Pitfall 4: Not Handling Zero/Missing Forecast Data
**What goes wrong:** Panic or display glitches when API returns incomplete data
**Why it happens:** Assuming all fields will be populated
**How to avoid:** Default values in domain types, nil checks in renderer
**Warning signs:** Crashes on certain locations or times of day

### Pitfall 5: Blocking on Render
**What goes wrong:** UI freezes while building complex layouts
**Why it happens:** String building is O(n) with many concatenations
**How to avoid:** Use strings.Builder for accumulating output
**Warning signs:** Noticeable delay before output appears

### Pitfall 6: Inconsistent Unit Display
**What goes wrong:** Mix of units (some celsius, some fahrenheit) or wrong unit labels
**Why it happens:** Forgetting to convert or label consistently
**How to avoid:** Single source of truth for units, helper functions that always include label
**Warning signs:** Numbers without context ("72" instead of "72F")

## Code Examples

Verified patterns from official sources:

### Terminal Width Detection
```go
// Source: golang.org/x/term documentation
import (
    "os"
    "golang.org/x/term"
)

func getTerminalSize() (width, height int) {
    w, h, err := term.GetSize(int(os.Stdout.Fd()))
    if err != nil {
        return 80, 24 // fallback defaults
    }
    return w, h
}
```

### Lipgloss Basic Styling
```go
// Source: github.com/charmbracelet/lipgloss README
import "github.com/charmbracelet/lipgloss"

var style = lipgloss.NewStyle().
    Bold(true).
    Foreground(lipgloss.Color("#FAFAFA")).
    Background(lipgloss.Color("#7D56F4")).
    PaddingTop(2).
    PaddingLeft(4).
    Width(22)

fmt.Println(style.Render("Hello, kitty"))
```

### Adaptive Colors
```go
// Source: lipgloss documentation
// Colors that adapt to light/dark terminal backgrounds
var subtleColor = lipgloss.AdaptiveColor{Light: "236", Dark: "248"}
var emphasisColor = lipgloss.AdaptiveColor{Light: "202", Dark: "214"}

style := lipgloss.NewStyle().Foreground(subtleColor)
```

### Layout Joining
```go
// Source: lipgloss README
// Horizontal join with bottom alignment
output := lipgloss.JoinHorizontal(lipgloss.Bottom, leftPane, centerPane, rightPane)

// Vertical join with center alignment
output := lipgloss.JoinVertical(lipgloss.Center, header, body, footer)
```

### Table Rendering
```go
// Source: lipgloss/table package docs
import "github.com/charmbracelet/lipgloss/table"

t := table.New().
    Headers("Day", "High", "Low", "Condition").
    Row("Mon", "72F", "54F", "Sunny").
    Row("Tue", "68F", "52F", "Cloudy").
    Border(lipgloss.RoundedBorder()).
    StyleFunc(func(row, col int) lipgloss.Style {
        if row == table.HeaderRow {
            return lipgloss.NewStyle().Bold(true)
        }
        return lipgloss.NewStyle()
    })

fmt.Println(t.String())
```

### Open-Meteo Forecast Request
```go
// Source: Open-Meteo documentation
// Extend existing GetCurrent to also fetch forecasts
url := fmt.Sprintf(
    "%s/forecast?latitude=%.4f&longitude=%.4f"+
        "&current=temperature_2m,relative_humidity_2m,apparent_temperature,is_day,precipitation,weather_code,cloud_cover,wind_speed_10m,wind_direction_10m,wind_gusts_10m,uv_index"+
        "&hourly=temperature_2m,weather_code,precipitation_probability"+
        "&daily=weather_code,temperature_2m_max,temperature_2m_min,sunrise,sunset,uv_index_max,precipitation_probability_max"+
        "&timezone=auto&forecast_days=7",
    baseURL, lat, lon,
)
```

### Unit Conversion Pattern
```go
// display/units.go - centralized unit formatting
type Units string

const (
    Metric   Units = "metric"
    Imperial Units = "imperial"
)

func FormatTemperature(celsius float64, units Units) string {
    if units == Imperial {
        f := celsius*9/5 + 32
        return fmt.Sprintf("%.0f\u00b0F", f)
    }
    return fmt.Sprintf("%.0f\u00b0C", celsius)
}

func FormatWindSpeed(kmh float64, units Units) string {
    if units == Imperial {
        mph := kmh * 0.621371
        return fmt.Sprintf("%.0f mph", mph)
    }
    return fmt.Sprintf("%.0f km/h", kmh)
}
```

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| fatih/color for terminal colors | charmbracelet/lipgloss | ~2022 | lipgloss adds layout, borders, adaptive colors |
| Manual ANSI codes | lipgloss style API | ~2022 | Cleaner code, automatic color degradation |
| termbox-go for TUI | bubbletea + lipgloss | ~2021 | More flexible, better composability |
| os/exec for terminal size | golang.org/x/term | Ongoing | Official package, better cross-platform |

**Deprecated/outdated:**
- **termbox-go**: Not actively maintained, use bubbletea for interactive TUIs
- **Raw ANSI escape sequences**: Use lipgloss for portability
- **fatih/color alone**: Fine for simple coloring, but lipgloss is better for layouts

## Open Questions

Things that couldn't be fully resolved:

1. **Exact breakpoint for two-column layout**
   - What we know: Need to fit ASCII icon (~15 chars) + data columns (~40 chars each)
   - What's unclear: Optimal breakpoint depends on final content width
   - Recommendation: Start at 100 chars, adjust during implementation based on actual rendered widths

2. **Time format locale detection**
   - What we know: Go's time package doesn't detect system 12/24-hour preference
   - What's unclear: Whether to use lctime package or simpler config-based approach
   - Recommendation: Use 24-hour by default, add config option later. Keep it simple for Phase 2.

3. **ASCII art icon sizing**
   - What we know: wego uses 5-line icons, wttr.in has similar
   - What's unclear: Whether to create compact variants for narrow terminals
   - Recommendation: Use single 5-line size, rely on layout adaptation

## Sources

### Primary (HIGH confidence)
- [golang.org/x/term](https://pkg.go.dev/golang.org/x/term) - Terminal size detection API
- [charmbracelet/lipgloss](https://pkg.go.dev/github.com/charmbracelet/lipgloss) - Full styling API
- [lipgloss/table](https://pkg.go.dev/github.com/charmbracelet/lipgloss/table) - Table rendering API
- [Open-Meteo Docs](https://open-meteo.com/en/docs) - Forecast API parameters

### Secondary (MEDIUM confidence)
- [wego frontends/ascii-art-table.go](https://github.com/schachmat/wego/blob/master/frontends/ascii-art-table.go) - ASCII icon patterns
- [go-figure](https://github.com/common-nighthawk/go-figure) - ASCII text generation

### Tertiary (LOW confidence)
- [lctime](https://pkg.go.dev/gitlab.com/variadico/lctime) - Locale-aware time formatting (may be overkill)

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH - lipgloss is clearly the standard, x/term is official
- Architecture: HIGH - patterns derived from lipgloss docs and wego implementation
- Pitfalls: MEDIUM - based on common Go TUI issues, some extrapolation
- Open-Meteo API: HIGH - verified against official documentation

**Research date:** 2026-01-18
**Valid until:** 2026-02-18 (30 days - lipgloss is stable, Open-Meteo API is stable)
