# Architecture Research: wx

**Domain:** CLI weather app with animated ASCII visuals
**Researched:** 2026-01-18
**Confidence:** HIGH (based on Context7, official Charm documentation, and established Go patterns)

## Component Overview

A Go CLI weather app with animated ASCII art requires five major components:

### 1. Weather Service Layer
**Responsibility:** Fetch and normalize weather data from external APIs
**Boundaries:** Knows nothing about display; returns domain types only

```go
type WeatherService interface {
    GetCurrent(location Location) (*Weather, error)
    GetForecast(location Location, days int) ([]Weather, error)
}
```

### 2. Location Service Layer
**Responsibility:** Resolve user location via IP geolocation or saved locations
**Boundaries:** Pure location logic; no weather or display concerns

```go
type LocationService interface {
    DetectFromIP() (*Location, error)
    GetSaved(name string) (*Location, error)
    SaveLocation(name string, loc Location) error
}
```

### 3. Animation Engine
**Responsibility:** Manage ASCII scene state, frame generation, and timing
**Boundaries:** Receives weather conditions; produces frame strings

```go
type Scene interface {
    Update() Scene           // Advance animation state
    Render() string          // Return current frame as string
    SetConditions(Weather)   // Adapt animation to weather
}
```

### 4. TUI Layer (Bubble Tea Model)
**Responsibility:** Handle user input, orchestrate rendering, manage application state
**Boundaries:** Coordinates services and scenes; owns the event loop

### 5. CLI Entry Layer (Cobra)
**Responsibility:** Parse flags/args, route to appropriate mode (interactive vs non-interactive)
**Boundaries:** Thin layer; delegates immediately to TUI or simple output

## Data Flow

```
User Input → Cobra CLI
                ↓
        [Mode Decision]
         ↙           ↘
    Interactive    Non-Interactive
        ↓              ↓
   Bubble Tea      Simple Print
        ↓              ↓
   ┌─────────────────────────────────┐
   │         Weather Service          │
   │    (API call → domain types)     │
   └─────────────────────────────────┘
                ↓
   ┌─────────────────────────────────┐
   │        Location Service          │
   │   (IP geoloc / saved locations)  │
   └─────────────────────────────────┘
                ↓
   ┌─────────────────────────────────┐
   │        Animation Engine          │
   │   (weather → scene → frames)     │
   └─────────────────────────────────┘
                ↓
           Terminal Output
```

### Interactive Mode Data Flow

1. **Init:** Cobra parses args → creates Bubble Tea program → Init() triggers location + weather fetch
2. **Fetch:** Weather command runs async → returns WeatherMsg to Update()
3. **Render:** Update() updates model state → triggers animation tick
4. **Animate:** Tick command fires at ~30fps → Update() advances scene → View() renders frame
5. **Input:** KeyMsg arrives → Update() handles (quit, refresh, change location)

### Non-Interactive Mode Data Flow

1. Cobra parses args → directly calls WeatherService
2. Weather data returned → single frame rendered via Scene.Render()
3. Output printed → process exits

## Animation Architecture

This is the core differentiator for wx. Based on Bubble Tea's Elm Architecture, animation works through the tick/render cycle.

### The Elm Architecture Pattern

Bubble Tea implements [The Elm Architecture](https://github.com/charmbracelet/bubbletea):
- **Model:** Application state struct
- **Update:** Pure function `(Model, Msg) → (Model, Cmd)`
- **View:** Pure function `Model → string`

Messages flow unidirectionally: User input → Update → Model → View → Display.

### Animation Tick Pattern

```go
type tickMsg time.Time

func tickCmd() tea.Cmd {
    return tea.Tick(time.Second/30, func(t time.Time) tea.Msg {
        return tickMsg(t)
    })
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    switch msg := msg.(type) {
    case tickMsg:
        m.scene = m.scene.Update()  // Advance animation
        return m, tickCmd()          // Schedule next tick
    }
    return m, nil
}

func (m model) View() string {
    return m.scene.Render()
}
```

**Key points from [official Bubble Tea documentation](https://pkg.go.dev/github.com/charmbracelet/bubbletea):**
- Framerate-based renderer (default 60 FPS) prevents excessive terminal updates
- `tea.Tick` schedules timer-based messages
- Commands run in isolated goroutines; never block the event loop
- All state changes happen in Update(), returned immediately

### Scene Management

Each weather condition maps to a scene type:

```go
type RainScene struct {
    drops     []Raindrop
    intensity float64
    wind      float64
    frame     int
}

type SnowScene struct {
    flakes    []Snowflake
    intensity float64
    wind      float64
    frame     int
}

type SunnyScene struct {
    rays      []Ray
    clouds    []Cloud
    frame     int
}
```

**Scene interface pattern:**

```go
type Scene interface {
    Update() Scene       // Returns new scene state (immutable pattern)
    Render() string      // Renders current frame
    Width() int
    Height() int
}

func SceneForConditions(w Weather, width, height int) Scene {
    switch w.Condition {
    case ConditionRain:
        return NewRainScene(w.Intensity, w.Wind, width, height)
    case ConditionSnow:
        return NewSnowScene(w.Intensity, w.Wind, width, height)
    case ConditionClear:
        return NewSunnyScene(width, height)
    // ...
    }
}
```

### Frame Rate Considerations

- **30 FPS** is sufficient for weather animations (rain, snow)
- Lower rates (15 FPS) may suffice for slower animations (clouds, sun rays)
- Bubble Tea's internal renderer caps at 60 FPS anyway
- Consider adaptive frame rate based on scene complexity

### ASCII Art Rendering

Based on [wego](https://github.com/schachmat/wego) and WeatherSpect patterns:

```go
// Particle-based animation (rain, snow)
type Particle struct {
    X, Y   float64
    VX, VY float64  // Velocity affected by wind
    Char   rune     // Character to render
}

func (p *Particle) Update(wind float64) {
    p.X += p.VX + wind
    p.Y += p.VY
    // Wrap or reset when off-screen
}

// Render particles to a buffer
func RenderParticles(particles []Particle, w, h int) string {
    buf := make([][]rune, h)
    for i := range buf {
        buf[i] = make([]rune, w)
        for j := range buf[i] {
            buf[i][j] = ' '
        }
    }
    for _, p := range particles {
        if int(p.Y) >= 0 && int(p.Y) < h && int(p.X) >= 0 && int(p.X) < w {
            buf[int(p.Y)][int(p.X)] = p.Char
        }
    }
    // Convert to string with newlines
    var sb strings.Builder
    for _, row := range buf {
        sb.WriteString(string(row))
        sb.WriteByte('\n')
    }
    return sb.String()
}
```

## Mode Switching

Based on [community patterns](https://leg100.github.io/en/posts/building-bubbletea-programs/) for Cobra + Bubble Tea integration:

### Shared Components

Both modes share:
- Weather service (API client)
- Location service
- Scene rendering logic
- Domain types

### Mode-Specific Code

```go
// cmd/root.go
var rootCmd = &cobra.Command{
    Use:   "wx",
    Short: "Beautiful weather in your terminal",
    RunE: func(cmd *cobra.Command, args []string) error {
        if nonInteractive {
            return runNonInteractive(args)
        }
        return runInteractive(args)
    },
}

func runNonInteractive(args []string) error {
    // Direct service calls, single render, exit
    weather, err := weatherService.GetCurrent(location)
    if err != nil {
        return err
    }
    scene := scenes.SceneForConditions(weather, 80, 24)
    fmt.Print(scene.Render())
    return nil
}

func runInteractive(args []string) error {
    // Start Bubble Tea program
    model := tui.NewModel(weatherService, locationService)
    p := tea.NewProgram(model, tea.WithAltScreen())
    _, err := p.Run()
    return err
}
```

### Detection Heuristics

```go
func shouldRunInteractive() bool {
    // Explicit flag overrides
    if forceInteractive {
        return true
    }
    if forceNonInteractive {
        return false
    }
    // Check if stdout is a TTY
    if fileInfo, _ := os.Stdout.Stat(); (fileInfo.Mode() & os.ModeCharDevice) == 0 {
        return false  // Piped output, use non-interactive
    }
    return true
}
```

## Suggested Build Order

Based on dependency analysis and [clean architecture principles](https://threedots.tech/post/introducing-clean-architecture/):

### Phase 1: Domain Foundation
**Build first because:** Everything depends on domain types

- `internal/domain/` - Weather, Location, Condition types
- Basic interfaces for services

```go
// internal/domain/weather.go
type Weather struct {
    Temperature float64
    Condition   Condition
    Humidity    int
    Wind        Wind
    // ...
}

type Condition int
const (
    ConditionClear Condition = iota
    ConditionCloudy
    ConditionRain
    ConditionSnow
    // ...
)
```

### Phase 2: Weather Service
**Build second because:** Core data source; animation depends on weather data

- `internal/weather/` - API client implementation
- Start with one API (OpenMeteo - no key required)
- Interface allows swapping backends later

### Phase 3: Static ASCII Art
**Build third because:** Validates rendering before adding animation complexity

- `internal/scenes/` - Scene types and rendering
- Start with static frames per condition
- Proves the visual concept works

### Phase 4: Animation Engine
**Build fourth because:** Requires scenes to exist first

- Add Update() methods to scenes
- Implement particle systems for rain/snow
- Test animation loop standalone

### Phase 5: TUI Integration
**Build fifth because:** Requires all above components

- `internal/tui/` - Bubble Tea model
- Wire services, scenes, and event loop
- Interactive mode complete

### Phase 6: CLI Polish
**Build last because:** Polish layer on working system

- Cobra command structure
- Non-interactive mode
- Config file support
- Location management

### Dependency Graph

```
Domain Types
     ↓
Weather Service ←──────────┐
     ↓                     │
Location Service           │
     ↓                     │
Scene Types ───────────────┤
     ↓                     │
Animation Engine           │
     ↓                     │
TUI Layer ─────────────────┘
     ↓
CLI Entry
```

## Package Structure

Recommended Go package layout following [standard conventions](https://github.com/golang-standards/project-layout):

```
wx/
├── cmd/
│   └── wx/
│       └── main.go              # Entry point (thin)
├── internal/
│   ├── domain/
│   │   ├── weather.go           # Weather, Condition types
│   │   ├── location.go          # Location type
│   │   └── config.go            # Config types
│   ├── weather/
│   │   ├── service.go           # WeatherService interface
│   │   ├── openmeteo/
│   │   │   └── client.go        # OpenMeteo implementation
│   │   └── openweather/
│   │   │   └── client.go        # OpenWeatherMap implementation
│   ├── location/
│   │   ├── service.go           # LocationService interface
│   │   ├── geoip.go             # IP geolocation
│   │   └── saved.go             # Saved locations
│   ├── scene/
│   │   ├── scene.go             # Scene interface
│   │   ├── rain.go              # Rain animation
│   │   ├── snow.go              # Snow animation
│   │   ├── sunny.go             # Sunny animation
│   │   ├── cloudy.go            # Cloudy animation
│   │   └── particles.go         # Shared particle system
│   ├── tui/
│   │   ├── model.go             # Bubble Tea model
│   │   ├── update.go            # Update logic
│   │   ├── view.go              # View rendering
│   │   ├── commands.go          # Async commands
│   │   └── keys.go              # Key bindings
│   ├── cli/
│   │   ├── root.go              # Root command
│   │   ├── config.go            # Config subcommand
│   │   └── location.go          # Location subcommand
│   └── config/
│       ├── config.go            # Config loading/saving
│       └── defaults.go          # Default values
├── go.mod
├── go.sum
└── README.md
```

### Package Responsibilities

| Package | Responsibility | Depends On |
|---------|---------------|------------|
| `domain` | Pure types, no logic | Nothing |
| `weather` | API integration | `domain` |
| `location` | Geolocation, storage | `domain` |
| `scene` | Animation logic | `domain` |
| `tui` | Bubble Tea integration | `domain`, `weather`, `location`, `scene` |
| `cli` | Cobra commands | `domain`, `tui` |
| `config` | Configuration | `domain` |

### Key Design Decisions

1. **`internal/` for everything** - No code intended for external reuse
2. **Domain types are pure** - No framework dependencies in `domain/`
3. **Services behind interfaces** - Easy testing and swapping implementations
4. **Scenes are immutable** - `Update()` returns new scene, follows Elm pattern
5. **TUI owns orchestration** - Single source of truth for application state

## Anti-Patterns to Avoid

Based on [Bubble Tea best practices](https://leg100.github.io/en/posts/building-bubbletea-programs/):

### 1. Blocking in Update()
**Bad:** Making API calls directly in Update()
**Good:** Return commands; let framework handle async

```go
// BAD - blocks event loop
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    weather, _ := m.service.GetCurrent(m.location)  // BLOCKS!
    m.weather = weather
    return m, nil
}

// GOOD - async via command
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    switch msg := msg.(type) {
    case refreshMsg:
        return m, m.fetchWeatherCmd()  // Runs async
    case weatherMsg:
        m.weather = msg.weather
        return m, nil
    }
    return m, nil
}
```

### 2. Direct Goroutine State Mutation
**Bad:** Spawning goroutines that modify model directly
**Good:** All state changes through Update() via messages

### 3. Hardcoded Dimensions
**Bad:** Fixed terminal size assumptions
**Good:** Use `tea.WindowSizeMsg` and adapt

```go
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    switch msg := msg.(type) {
    case tea.WindowSizeMsg:
        m.width = msg.Width
        m.height = msg.Height
        m.scene = scene.Resize(m.scene, m.width, m.height)
        return m, nil
    }
    return m, nil
}
```

### 4. Monolithic Model
**Bad:** Single huge model struct with all state
**Good:** Compose smaller models; route messages

## Sources

### Primary (HIGH Confidence)
- [Bubble Tea GitHub](https://github.com/charmbracelet/bubbletea) - Official framework documentation
- [Bubble Tea pkg.go.dev](https://pkg.go.dev/github.com/charmbracelet/bubbletea) - API reference
- [Building Bubble Tea Programs](https://leg100.github.io/en/posts/building-bubbletea-programs/) - Best practices guide

### Secondary (MEDIUM Confidence)
- [wego](https://github.com/schachmat/wego) - Existing Go weather CLI with ASCII art
- [golang-standards/project-layout](https://github.com/golang-standards/project-layout) - Go project structure conventions
- [Clean Architecture in Go](https://threedots.tech/post/introducing-clean-architecture/) - Architectural patterns

### Tertiary (LOW Confidence - community patterns)
- [Inngest Blog on Bubbletea](https://www.inngest.com/blog/interactive-clis-with-bubbletea) - Integration patterns
- [WeatherSpect](https://github.com/AnotherFoxGuy/weatherspect) - ASCII weather animation concepts
