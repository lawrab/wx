package scenes

import (
	"math"
	"math/rand"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/lrabbets/wx/internal/animation"
	"github.com/lrabbets/wx/internal/domain"
)

// Snow flake characters: '*' for large, '+' for medium, '.' and 'o' for small
var snowChars = []rune{'*', '+', '.', 'o'}

// SnowScene animates drifting snowflakes.
type SnowScene struct {
	emitter   *animation.Emitter
	width     int
	height    int
	intensity float64 // 0.0-1.0, derived from precipitation amount
	windPhase float64 // For sinusoidal horizontal drift
}

// NewSnowScene creates a new snow animation scene.
func NewSnowScene() *SnowScene {
	return &SnowScene{
		emitter:   animation.NewEmitter(80, 20, 0.5),
		width:     80,
		height:    20,
		intensity: 0.5,
		windPhase: 0,
	}
}

// Update advances the snow animation by one frame.
func (s *SnowScene) Update() {
	// Increment wind phase for sinusoidal drift
	s.windPhase += 0.05

	// Calculate wind effect
	wind := math.Sin(s.windPhase) * 0.3

	// Spawn new flakes based on intensity
	maxSpawn := int(s.intensity * 1.5)
	if maxSpawn < 1 {
		maxSpawn = 1
	}

	// Only spawn if we have room (max 50 particles)
	toSpawn := s.emitter.SpawnCount()
	if toSpawn > maxSpawn {
		toSpawn = maxSpawn
	}

	for i := 0; i < toSpawn && len(s.emitter.Particles) < 50; i++ {
		// Random X across width, Y=0 (top)
		x := rand.Float64() * float64(s.emitter.Width)
		// VY: 0.15-0.3 (slow fall, much slower than rain)
		vy := 0.15 + rand.Float64()*0.15
		// Select character
		charIdx := rand.Intn(len(snowChars))
		// Life based on how far it needs to fall
		life := int(float64(s.emitter.Height)/vy) + 20

		s.emitter.AddParticle(&animation.Particle{
			X:    x,
			Y:    0,
			VX:   0,
			VY:   vy,
			Char: snowChars[charIdx],
			Life: life,
		})
	}

	// Apply wind drift to all particles before update
	for _, p := range s.emitter.Particles {
		// Wind effect plus random jitter (-0.1 to 0.1)
		jitter := (rand.Float64() - 0.5) * 0.2
		p.X += wind + jitter
	}

	s.emitter.Update()
}

// Render returns the snow scene as a string for the given dimensions.
func (s *SnowScene) Render(width, height int) string {
	s.width = width
	animHeight := height / 3
	if animHeight < 5 {
		animHeight = 5
	}
	s.height = animHeight

	// Create 2D rune buffer filled with spaces
	buffer := make([][]rune, animHeight)
	for y := range buffer {
		buffer[y] = make([]rune, width)
		for x := range buffer[y] {
			buffer[y][x] = ' '
		}
	}

	// Place particles in buffer
	s.emitter.RenderToBuffer(buffer)

	// Convert buffer to string
	var sb strings.Builder
	for _, row := range buffer {
		sb.WriteString(string(row))
		sb.WriteRune('\n')
	}

	// Apply white color (ANSI color 255 - bright white)
	style := lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "255", Dark: "255"})
	return style.Render(sb.String())
}

// Resize handles terminal resize events.
func (s *SnowScene) Resize(width, height int) {
	s.width = width
	animHeight := height / 3
	if animHeight < 5 {
		animHeight = 5
	}
	s.height = animHeight
	s.emitter.Resize(width, animHeight)
}

// SetWeather updates the snow intensity based on weather data.
func (s *SnowScene) SetWeather(weather *domain.Weather) {
	if weather == nil {
		return
	}

	// Map precipitation amount to intensity: 0mm=0.3, 5mm+=1.0, linear between
	precip := weather.Precipitation
	if precip <= 0 {
		s.intensity = 0.3
	} else if precip >= 5 {
		s.intensity = 1.0
	} else {
		s.intensity = 0.3 + (precip/5.0)*0.7
	}

	// Update emitter rate based on intensity (snow is slower)
	s.emitter.Rate = s.intensity * 1.0
}
