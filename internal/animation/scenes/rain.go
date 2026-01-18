package scenes

import (
	"math/rand"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/lrabbets/wx/internal/animation"
	"github.com/lrabbets/wx/internal/domain"
)

// Rain drop characters: '|' for heavy, ':' for medium, '.' and ',' for light
var rainChars = []rune{'|', ':', '.', ','}

// RainScene animates falling rain drops.
type RainScene struct {
	emitter   *animation.Emitter
	width     int
	height    int
	intensity float64 // 0.0-1.0, derived from precipitation amount
}

// NewRainScene creates a new rain animation scene.
func NewRainScene() *RainScene {
	return &RainScene{
		emitter:   animation.NewEmitter(80, 20, 2.0),
		width:     80,
		height:    20,
		intensity: 0.5,
	}
}

// Update advances the rain animation by one frame.
func (s *RainScene) Update() {
	// Spawn new drops based on intensity
	maxSpawn := int(s.intensity * 3)
	if maxSpawn < 1 {
		maxSpawn = 1
	}

	// Only spawn if we have room (max 100 particles)
	toSpawn := s.emitter.SpawnCount()
	if toSpawn > maxSpawn {
		toSpawn = maxSpawn
	}

	for i := 0; i < toSpawn && len(s.emitter.Particles) < 100; i++ {
		// Random X across width, Y=0 (top)
		x := rand.Float64() * float64(s.emitter.Width)
		// VY: 0.5-1.0 (fast fall)
		vy := 0.5 + rand.Float64()*0.5
		// Select character based on intensity
		charIdx := rand.Intn(len(rainChars))
		// Life based on how far it needs to fall
		life := int(float64(s.emitter.Height) / vy) + 10

		s.emitter.AddParticle(&animation.Particle{
			X:    x,
			Y:    0,
			VX:   0,
			VY:   vy,
			Char: rainChars[charIdx],
			Life: life,
		})
	}

	s.emitter.Update()
}

// Render returns the rain scene as a string for the given dimensions.
func (s *RainScene) Render(width, height int) string {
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

	// Apply blue color (ANSI color 39 - light blue)
	style := lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "39", Dark: "39"})
	return style.Render(sb.String())
}

// Resize handles terminal resize events.
func (s *RainScene) Resize(width, height int) {
	s.width = width
	animHeight := height / 3
	if animHeight < 5 {
		animHeight = 5
	}
	s.height = animHeight
	s.emitter.Resize(width, animHeight)
}

// SetWeather updates the rain intensity based on weather data.
func (s *RainScene) SetWeather(weather *domain.Weather) {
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

	// Update emitter rate based on intensity
	s.emitter.Rate = s.intensity * 4
}
