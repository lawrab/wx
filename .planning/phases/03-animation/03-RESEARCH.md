# Phase 3: Animation - Research

**Researched:** 2026-01-18
**Domain:** Terminal animation, ASCII art effects, Go TUI frameworks
**Confidence:** HIGH

## Summary

This phase adds animated weather scenes to the existing static display. The research covers terminal animation architecture, particle systems for weather effects, and integration with the existing lipgloss-based display system.

The primary approach is to use **Bubbletea** (Charm's TUI framework) for animation lifecycle management. Bubbletea provides a proven Model-View-Update (MVU) architecture with 60fps framerate-based rendering, eliminating flicker through intelligent screen updates. For weather-specific animations (rain, snow, clouds, sun), we'll implement a **particle system** pattern where individual elements (raindrops, snowflakes, cloud sprites) are tracked and updated each frame.

The key architectural insight is that animation requires a fundamentally different program structure than static output. The current CLI prints once and exits; animation requires an event loop that continuously updates and re-renders. Bubbletea provides this loop with proper terminal handling (alternate screen buffer, cleanup on exit, signal handling).

**Primary recommendation:** Implement Bubbletea-based animated display with custom particle system for weather effects, using lipgloss v2's new Canvas/Layer API for compositing animated elements over static weather data.

## Standard Stack

The established libraries/tools for this domain:

### Core
| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| [charmbracelet/bubbletea](https://github.com/charmbracelet/bubbletea) | v1.x or v2-beta | TUI framework with animation loop | De facto standard for Go terminal apps. Provides MVU architecture, 60fps renderer, proper terminal handling |
| [charmbracelet/lipgloss](https://github.com/charmbracelet/lipgloss) | v2.x | Styling and layout (already in use) | v2 adds Canvas/Layer API for compositing animated elements |
| [golang.org/x/term](https://pkg.go.dev/golang.org/x/term) | latest | Terminal size detection (already in use) | Official Go library, cross-platform |

### Supporting
| Library | Version | Purpose | When to Use |
|---------|---------|---------|-------------|
| [charmbracelet/harmonica](https://github.com/charmbracelet/harmonica) | v0.2.0 | Spring physics animation | Smooth easing for sun rays, cloud movements |
| [charmbracelet/bubbles](https://github.com/charmbracelet/bubbles) | latest | Pre-built components | Reference patterns only (spinner shows animation structure) |

### Alternatives Considered
| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| Bubbletea | Raw ANSI + goroutine | Bubbletea handles terminal state, signals, cleanup; raw approach requires manual handling |
| Custom particle system | go-asciisprite | go-asciisprite uses termbox (older); custom gives control over lipgloss integration |
| Bubbletea | sysc-Go | sysc-Go has pre-built rain effect but doesn't integrate with existing lipgloss styles |

**Installation:**
```bash
go get github.com/charmbracelet/bubbletea@latest
go get github.com/charmbracelet/lipgloss@v2  # If v2 stable, otherwise stay on v1
go get github.com/charmbracelet/harmonica@latest
```

## Architecture Patterns

### Recommended Project Structure
```
internal/
├── animation/              # NEW - Animation engine
│   ├── model.go            # Bubbletea model (state container)
│   ├── update.go           # Message handling and state updates
│   ├── view.go             # Render function composing all layers
│   ├── tick.go             # Frame timing and tick messages
│   ├── scenes/             # Weather scene implementations
│   │   ├── rain.go         # Rain particle system
│   │   ├── snow.go         # Snow particle system
│   │   ├── clouds.go       # Cloud movement
│   │   ├── sun.go          # Sun ray animation
│   │   └── scene.go        # Scene interface
│   └── particles/          # Particle system core
│       ├── particle.go     # Particle struct and behavior
│       └── emitter.go      # Particle spawning logic
├── display/                # Existing - Static rendering
│   └── ...                 # Keep as-is, animation builds on top
└── cli/
    └── root.go             # Add --animate flag
```

### Pattern 1: Bubbletea Model-View-Update
**What:** The core Elm Architecture pattern for managing animation state
**When to use:** Always - this is the foundation of Bubbletea
**Example:**
```go
// animation/model.go
package animation

import (
    "time"
    tea "github.com/charmbracelet/bubbletea"
    "github.com/lrabbets/wx/internal/domain"
)

type Model struct {
    weather    *domain.Weather  // Current weather data
    scene      Scene            // Active weather scene
    width      int              // Terminal width
    height     int              // Terminal height
    frameCount int              // For animation timing
}

func (m Model) Init() tea.Cmd {
    return tick() // Start animation loop
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    switch msg := msg.(type) {
    case tea.KeyMsg:
        if msg.String() == "q" || msg.String() == "ctrl+c" {
            return m, tea.Quit
        }
    case tea.WindowSizeMsg:
        m.width = msg.Width
        m.height = msg.Height
    case tickMsg:
        m.frameCount++
        m.scene.Update()
        return m, tick()
    }
    return m, nil
}

func (m Model) View() string {
    return m.scene.Render(m.width, m.height)
}
```

### Pattern 2: Tick-Based Animation Loop
**What:** Using tea.Tick to create consistent frame timing
**When to use:** All animations - creates the 60fps loop
**Example:**
```go
// animation/tick.go
package animation

import (
    "time"
    tea "github.com/charmbracelet/bubbletea"
)

const targetFPS = 30 // 30fps is sufficient for ASCII art
const frameDuration = time.Second / targetFPS

type tickMsg time.Time

func tick() tea.Cmd {
    return tea.Tick(frameDuration, func(t time.Time) tea.Msg {
        return tickMsg(t)
    })
}
```

### Pattern 3: Particle System for Weather Effects
**What:** Individual particles (drops, flakes) with position, velocity, and lifecycle
**When to use:** Rain, snow, drizzle effects
**Example:**
```go
// animation/particles/particle.go
package particles

type Particle struct {
    X, Y       float64 // Position (float for sub-character movement)
    VX, VY     float64 // Velocity
    Char       rune    // Display character ('|', '*', '.', etc.)
    Life       int     // Frames remaining before respawn
    MaxLife    int     // Initial life for reset
}

func (p *Particle) Update() {
    p.X += p.VX
    p.Y += p.VY
    p.Life--
}

func (p *Particle) IsAlive() bool {
    return p.Life > 0
}

// Emitter spawns particles from a region
type Emitter struct {
    Particles []*Particle
    Width     int     // Spawn width
    Rate      float64 // Particles per frame
    accumulator float64
}

func (e *Emitter) Update() {
    e.accumulator += e.Rate
    for e.accumulator >= 1 {
        e.spawn()
        e.accumulator--
    }
    for _, p := range e.Particles {
        p.Update()
    }
}
```

### Pattern 4: Scene Interface for Weather Conditions
**What:** Common interface for all weather animations
**When to use:** Polymorphic scene selection based on weather condition
**Example:**
```go
// animation/scenes/scene.go
package scenes

import "github.com/lrabbets/wx/internal/domain"

type Scene interface {
    Update()                           // Advance one frame
    Render(width, height int) string   // Render to string
    SetWeather(weather *domain.Weather) // Update weather data
}

func NewScene(condition domain.Condition, isDay bool) Scene {
    switch condition {
    case domain.ConditionRain, domain.ConditionShowers:
        return NewRainScene()
    case domain.ConditionSnow:
        return NewSnowScene()
    case domain.ConditionCloudy, domain.ConditionPartlyCloudy:
        return NewCloudScene(condition, isDay)
    case domain.ConditionClear:
        return NewSunScene(isDay)
    case domain.ConditionThunderstorm:
        return NewThunderstormScene()
    default:
        return NewSunScene(isDay) // Default to clear
    }
}
```

### Pattern 5: Layer Composition with Static Content
**What:** Overlay animated elements on static weather data display
**When to use:** When animation area and data area coexist
**Example (lipgloss v2 Canvas):**
```go
// animation/view.go
import "github.com/charmbracelet/lipgloss"

func (m Model) View() string {
    // Static weather info (reuse existing display package)
    staticInfo := display.RenderCurrent(...)

    // Animated scene (rain, snow, etc.)
    animatedScene := m.scene.Render(m.width, m.height)

    // Compose with lipgloss v2 Canvas (if available)
    // Or with lipgloss.JoinVertical for v1
    return lipgloss.JoinVertical(lipgloss.Left,
        animatedScene,
        staticInfo,
    )
}
```

### Anti-Patterns to Avoid
- **Blocking in Update():** Never sleep or do I/O in Update - use tea.Cmd for async operations
- **Modifying state outside Update():** Creates race conditions; all changes through message passing
- **Ignoring WindowSizeMsg:** Animation bounds must adapt to terminal resize
- **High particle counts without culling:** Remove off-screen particles to maintain performance
- **Frame-rate dependent physics:** Use delta time for consistent animation speed across machines

## Don't Hand-Roll

Problems that look simple but have existing solutions:

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| Animation event loop | Custom goroutine + ANSI | Bubbletea tea.Program | Terminal state, signals, cleanup all handled |
| Screen clearing/redraw | Raw `\033[2J` escape codes | Bubbletea renderer | Bubbletea uses smart diff-based updates, prevents flicker |
| Frame timing | `time.Sleep` in loop | `tea.Tick` command | Decoupled from render, proper message-based timing |
| Terminal alternate screen | Manual `\033[?1049h` | `tea.WithAltScreen()` | Automatic cleanup on exit, signal handling |
| Easing functions | Math formulas | charmbracelet/harmonica | Physics-based springs, tested edge cases |
| Color degradation | Manual terminal detection | lipgloss.Color() | Automatic profile detection and fallback |

**Key insight:** Bubbletea's renderer already does intelligent screen updates at 60fps max, comparing previous and current View() output to minimize terminal writes. Hand-rolling this leads to flicker and performance issues.

## Common Pitfalls

### Pitfall 1: Blocking the Event Loop
**What goes wrong:** UI freezes, animation stutters
**Why it happens:** Expensive operations in Update() or View()
**How to avoid:** Keep Update() and View() fast (<1ms). Offload work to tea.Cmd goroutines.
**Warning signs:** Sluggish input response, frame drops

### Pitfall 2: Too Many Particles
**What goes wrong:** CPU usage spikes, frames drop below 30fps
**Why it happens:** Hundreds of particles each doing math and string operations
**How to avoid:** Cap particle count (50-100 for rain, 30-50 for snow), cull off-screen particles, use object pooling
**Warning signs:** `top` shows high CPU, animation visibly stutters

### Pitfall 3: Alternate Screen Content Loss
**What goes wrong:** Weather data scrolls away in normal mode; can't copy text
**Why it happens:** Alt screen is separate buffer; some users prefer inline output
**How to avoid:** Make animation opt-in via `--animate` flag; default to static output
**Warning signs:** User complaints about text selection, scrollback loss

### Pitfall 4: Hardcoded Animation Dimensions
**What goes wrong:** Animation clips or has gaps when terminal resizes
**Why it happens:** Particle spawn bounds set once at startup
**How to avoid:** Handle tea.WindowSizeMsg, recalculate scene bounds on resize
**Warning signs:** Particles spawn in wrong area after resize

### Pitfall 5: Inconsistent Frame Timing
**What goes wrong:** Animation speed varies between machines
**Why it happens:** Physics tied to frame count instead of elapsed time
**How to avoid:** Pass delta time to Update(), scale velocities accordingly (or use fixed timestep)
**Warning signs:** Animation faster on powerful machines, slower on weak ones

### Pitfall 6: Forgetting Cleanup on Exit
**What goes wrong:** Terminal left in weird state (no cursor, wrong colors, alt screen stuck)
**Why it happens:** Ctrl+C without proper signal handling
**How to avoid:** Use Bubbletea (handles SIGINT/SIGTERM), or ensure deferred cleanup
**Warning signs:** Need to run `reset` command after Ctrl+C

## Code Examples

Verified patterns from official sources and research:

### Rain Scene Implementation
```go
// animation/scenes/rain.go
package scenes

import (
    "math/rand"
    "strings"
    "github.com/charmbracelet/lipgloss"
)

type RainDrop struct {
    X, Y   float64
    Speed  float64
    Char   rune
}

type RainScene struct {
    drops      []RainDrop
    width      int
    height     int
    intensity  float64 // 0.0-1.0, from weather data
}

func NewRainScene() *RainScene {
    return &RainScene{
        drops:     make([]RainDrop, 0, 100),
        intensity: 0.5,
    }
}

func (s *RainScene) Update() {
    // Spawn new drops based on intensity
    spawns := int(s.intensity * 3) // 0-3 new drops per frame
    for i := 0; i < spawns; i++ {
        if len(s.drops) < 100 { // Cap total drops
            s.drops = append(s.drops, RainDrop{
                X:     rand.Float64() * float64(s.width),
                Y:     0,
                Speed: 0.5 + rand.Float64()*0.5, // Variable fall speed
                Char:  []rune{'|', ':', '.', ','}[rand.Intn(4)],
            })
        }
    }

    // Update existing drops
    alive := s.drops[:0]
    for _, d := range s.drops {
        d.Y += d.Speed
        if d.Y < float64(s.height) {
            alive = append(alive, d)
        }
    }
    s.drops = alive
}

func (s *RainScene) Render(width, height int) string {
    s.width = width
    s.height = height / 3 // Use top third for animation

    // Create 2D buffer
    lines := make([][]rune, s.height)
    for i := range lines {
        lines[i] = make([]rune, width)
        for j := range lines[i] {
            lines[i][j] = ' '
        }
    }

    // Place drops
    for _, d := range s.drops {
        x, y := int(d.X), int(d.Y)
        if x >= 0 && x < width && y >= 0 && y < s.height {
            lines[y][x] = d.Char
        }
    }

    // Convert to string
    var sb strings.Builder
    style := lipgloss.NewStyle().Foreground(lipgloss.Color("39")) // Blue
    for _, line := range lines {
        sb.WriteString(style.Render(string(line)))
        sb.WriteRune('\n')
    }
    return sb.String()
}
```

### Snow Scene (Slower, Drifting)
```go
// animation/scenes/snow.go
package scenes

type SnowFlake struct {
    X, Y   float64
    VX     float64 // Horizontal drift
    VY     float64 // Fall speed
    Char   rune
}

type SnowScene struct {
    flakes    []SnowFlake
    width     int
    height    int
    windPhase float64 // For sinusoidal drift
}

func (s *SnowScene) Update() {
    s.windPhase += 0.05 // Slow wind cycle

    // Spawn new flakes
    if len(s.flakes) < 50 && rand.Float64() < 0.3 {
        s.flakes = append(s.flakes, SnowFlake{
            X:    rand.Float64() * float64(s.width),
            Y:    0,
            VX:   0, // Will be modified by wind
            VY:   0.2 + rand.Float64()*0.15, // Slow fall
            Char: []rune{'*', '+', '.', 'o'}[rand.Intn(4)],
        })
    }

    // Update flakes with sinusoidal drift
    wind := math.Sin(s.windPhase) * 0.3
    alive := s.flakes[:0]
    for _, f := range s.flakes {
        f.X += wind + (rand.Float64()-0.5)*0.1 // Wind + jitter
        f.Y += f.VY
        if f.Y < float64(s.height) {
            alive = append(alive, f)
        }
    }
    s.flakes = alive
}
```

### Sun Rays Animation (Pulsing)
```go
// animation/scenes/sun.go
package scenes

import (
    "math"
    "github.com/charmbracelet/harmonica"
)

type SunScene struct {
    rayLength float64
    spring    harmonica.Spring
    velocity  float64
    target    float64
    frameNum  int
}

func NewSunScene(isDay bool) *SunScene {
    s := &SunScene{
        rayLength: 1.0,
        spring:    harmonica.NewSpring(harmonica.FPS(30), 2.0, 0.3), // Slow, bouncy
        target:    1.5,
    }
    return s
}

func (s *SunScene) Update() {
    s.frameNum++

    // Oscillate target for pulsing effect
    s.target = 1.0 + 0.5*math.Sin(float64(s.frameNum)*0.05)

    // Smooth spring animation toward target
    s.rayLength, s.velocity = s.spring.Update(s.rayLength, s.velocity, s.target)
}

func (s *SunScene) Render(width, height int) string {
    // Use rayLength to scale the sun icon
    // Scale determines how far rays extend
    scale := s.rayLength

    // Render sun with variable ray length
    // (implementation uses scaled ASCII art)
    return renderSunWithScale(scale)
}
```

### Main Animation Entry Point
```go
// animation/animate.go
package animation

import (
    tea "github.com/charmbracelet/bubbletea"
    "github.com/lrabbets/wx/internal/domain"
    "github.com/lrabbets/wx/internal/weather"
)

func Run(weatherData *weather.WeatherData, loc *domain.Location) error {
    scene := scenes.NewScene(
        weatherData.Current.Condition,
        weatherData.Current.IsDay,
    )
    scene.SetWeather(weatherData.Current)

    model := Model{
        weather: weatherData.Current,
        scene:   scene,
    }

    p := tea.NewProgram(
        model,
        tea.WithAltScreen(), // Fullscreen animation
        tea.WithFPS(30),     // 30fps is enough for ASCII
    )

    _, err := p.Run()
    return err
}
```

### CLI Integration
```go
// cli/root.go additions
var animateFlag bool

func init() {
    rootCmd.Flags().BoolVarP(&animateFlag, "animate", "a", false, "Show animated weather scene")
}

func runWeather(cmd *cobra.Command, args []string) error {
    // ... existing weather fetch code ...

    if animateFlag {
        return animation.Run(weatherData, loc)
    }

    // Existing static display
    output := display.Render(...)
    fmt.Print(output)
    return nil
}
```

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| termbox-go for TUI | charmbracelet/bubbletea | ~2021 | More flexible, better composability, active maintenance |
| Manual ANSI escape sequences | lipgloss + bubbletea renderer | ~2022 | Intelligent diff rendering, automatic cleanup |
| Separate animation libraries | Integrated Charm ecosystem | Ongoing | lipgloss + bubbletea + harmonica work together |
| Fixed frame rate loops | Message-based ticks | Native to bubbletea | Decoupled timing, better responsiveness |
| lipgloss v1 manual layout | lipgloss v2 Canvas/Layer API | 2025 | Native Z-ordering, positional compositing |

**Deprecated/outdated:**
- **termbox-go**: Not actively maintained since 2019
- **Raw ANSI escape codes in applications**: Use lipgloss/bubbletea for portability
- **go-asciisprite with termbox**: Works but ties to unmaintained termbox

## Open Questions

Things that couldn't be fully resolved:

1. **lipgloss v2 stability for production**
   - What we know: v2 has Canvas/Layer API, currently in beta
   - What's unclear: Whether v2 is stable enough for this project
   - Recommendation: Start with v1 patterns (JoinVertical/JoinHorizontal), upgrade to v2 Canvas later if beneficial

2. **Optimal particle count for performance**
   - What we know: 50-100 particles typical in examples, depends on terminal emulator
   - What's unclear: Exact performance characteristics on user's NixOS setup
   - Recommendation: Start with conservative counts (50 rain, 30 snow), profile if needed

3. **Animation area vs data area split**
   - What we know: Need space for both animated scene and weather data
   - What's unclear: Best visual ratio (1/3 animation? 1/2? configurable?)
   - Recommendation: Start with animation in top third, static data below; make configurable later

4. **Cloud animation approach**
   - What we know: Clouds should "float across" - could be sprites or procedural
   - What's unclear: Best visual representation given 15x5 icon constraint
   - Recommendation: Use larger cloud sprites that scroll horizontally across top of screen

## Sources

### Primary (HIGH confidence)
- [charmbracelet/bubbletea](https://github.com/charmbracelet/bubbletea) - Official repo, README, examples
- [pkg.go.dev/bubbletea](https://pkg.go.dev/github.com/charmbracelet/bubbletea) - API documentation
- [bubbles/spinner](https://pkg.go.dev/github.com/charmbracelet/bubbles/spinner) - Animation pattern reference
- [charmbracelet/harmonica](https://github.com/charmbracelet/harmonica) - Spring animation library
- [lipgloss releases](https://github.com/charmbracelet/lipgloss/releases) - v2 Canvas/Layer API

### Secondary (MEDIUM confidence)
- [Tips for building Bubble Tea programs](https://leg100.github.io/en/posts/building-bubbletea-programs/) - Performance tips
- [CosPlay particle system](https://cosplayengine.com/devguide/particle.html) - Particle architecture reference
- [go-rain](https://github.com/ak-tr/go-rain) - Rain effect implementation reference
- [sysc-Go](https://github.com/Nomadcxx/sysc-Go) - Terminal animation patterns

### Tertiary (LOW confidence)
- [go-asciisprite](https://github.com/pdevine/go-asciisprite) - Sprite animation (uses termbox, not recommended)

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH - Bubbletea is clearly the Go TUI standard, well-documented
- Architecture: HIGH - MVU pattern well-established, particle systems proven
- Pitfalls: HIGH - Based on official docs and community tips
- Weather scene implementations: MEDIUM - Will need iteration during implementation

**Research date:** 2026-01-18
**Valid until:** 2026-02-18 (30 days - Bubbletea/lipgloss ecosystem is stable)
