package scenes

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/lrabbets/wx/internal/domain"
)

// Sun frames at different ray lengths for pulsing animation.
var sunFrames = [][]string{
	// Frame 0: short rays
	{
		"    |    ",
		"  \\ . /  ",
		" - (O) - ",
		"  / ' \\  ",
		"    |    ",
	},
	// Frame 1: medium rays
	{
		"   \\|/   ",
		"  --*--  ",
		" - (O) - ",
		"  --*--  ",
		"   /|\\   ",
	},
	// Frame 2: long rays
	{
		"  \\ | /  ",
		"   \\|/   ",
		"-- (O) --",
		"   /|\\   ",
		"  / | \\  ",
	},
}

// Moon frames (single frame - no pulsing for night).
var moonFrames = [][]string{
	{
		"         ",
		"    *    ",
		"   (  )  ",
		"    *)   ",
		"         ",
	},
}

// SunScene animates pulsing sun rays or displays a static moon.
type SunScene struct {
	frameIndex   int  // Current animation frame
	frameDelay   int  // Frames to wait before advancing
	frameCounter int  // Counts frames for delay
	width        int  // Terminal width
	height       int  // Terminal height
	isDay        bool // Day (sun) or night (moon)
	direction    int  // 1 for forward, -1 for backward (ping-pong)
}

// NewSunScene creates a new sun/moon animation scene.
func NewSunScene(isDay bool) *SunScene {
	return &SunScene{
		frameIndex:   0,
		frameDelay:   10, // Pulse every ~10 frames = ~3 pulses/sec at 30fps
		frameCounter: 0,
		width:        80,
		height:       24,
		isDay:        isDay,
		direction:    1,
	}
}

// Update advances the sun animation by one frame.
func (s *SunScene) Update() {
	// Moon doesn't animate
	if !s.isDay {
		return
	}

	s.frameCounter++
	if s.frameCounter >= s.frameDelay {
		s.frameCounter = 0

		// Ping-pong animation: 0 -> 1 -> 2 -> 1 -> 0
		s.frameIndex += s.direction
		if s.frameIndex >= len(sunFrames)-1 {
			s.frameIndex = len(sunFrames) - 1
			s.direction = -1
		} else if s.frameIndex <= 0 {
			s.frameIndex = 0
			s.direction = 1
		}
	}
}

// Render returns the sun/moon scene as a string for the given dimensions.
func (s *SunScene) Render(width, height int) string {
	s.width = width
	s.height = height

	// Select frame based on day/night
	var frame []string
	if s.isDay {
		frame = sunFrames[s.frameIndex]
	} else {
		frame = moonFrames[0]
	}

	// Calculate centering
	frameWidth := len(frame[0])
	frameHeight := len(frame)
	leftPad := (width - frameWidth) / 2
	if leftPad < 0 {
		leftPad = 0
	}

	// Create output with vertical padding and centered sprite
	var sb strings.Builder
	padding := strings.Repeat(" ", leftPad)

	// Add some top padding (1/6 of animation area)
	animHeight := height / 3
	if animHeight < 5 {
		animHeight = 5
	}
	topPad := (animHeight - frameHeight) / 4
	if topPad < 0 {
		topPad = 0
	}

	// Empty lines for top padding
	for i := 0; i < topPad; i++ {
		sb.WriteString(strings.Repeat(" ", width))
		sb.WriteRune('\n')
	}

	// Select color
	var style lipgloss.Style
	if s.isDay {
		// Yellow for sun (ANSI 226)
		style = lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "226", Dark: "226"})
	} else {
		// White for moon (ANSI 255)
		style = lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "255", Dark: "255"})
	}

	// Render the sprite lines
	for _, line := range frame {
		// Pad line to full width for consistent output
		fullLine := padding + line
		if len(fullLine) < width {
			fullLine += strings.Repeat(" ", width-len(fullLine))
		}
		sb.WriteString(style.Render(fullLine))
		sb.WriteRune('\n')
	}

	// Fill remaining animation area with empty lines
	linesWritten := topPad + frameHeight
	for i := linesWritten; i < animHeight; i++ {
		sb.WriteString(strings.Repeat(" ", width))
		sb.WriteRune('\n')
	}

	return sb.String()
}

// Resize handles terminal resize events.
func (s *SunScene) Resize(width, height int) {
	s.width = width
	s.height = height
}

// SetWeather updates the scene based on weather data.
func (s *SunScene) SetWeather(weather *domain.Weather) {
	if weather == nil {
		return
	}
	s.isDay = weather.IsDay
}
