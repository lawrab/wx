// Package scenes implements weather animation scenes.
package scenes

import (
	"math/rand"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/lrabbets/wx/internal/domain"
)

// Cloud sprites of varying sizes.
var cloudSmall = []string{
	"  .--.  ",
	" (    ) ",
	"  '--'  ",
}

var cloudMedium = []string{
	"    .--.    ",
	" .-(    )-. ",
	"(__.--.__) ",
}

var cloudLarge = []string{
	"      .---.      ",
	"   .-(     )-.   ",
	" .(   .--.   ). ",
	"(__.-(    )-.__)",
	"      '--'      ",
}

// Cloud represents a single cloud sprite moving across the screen.
type Cloud struct {
	X      float64  // Horizontal position
	Y      int      // Vertical position (row)
	Speed  float64  // Movement speed
	Sprite []string // Cloud sprite
}

// CloudScene animates clouds floating horizontally.
type CloudScene struct {
	clouds     []Cloud
	width      int
	height     int
	cloudCover int  // 0-100 from weather
	isDay      bool // Day/night for color
}

// NewCloudScene creates a new cloud animation scene.
func NewCloudScene(cloudCover int, isDay bool) *CloudScene {
	s := &CloudScene{
		cloudCover: cloudCover,
		isDay:      isDay,
		width:      80, // Default, will be updated on first Render
		height:     24,
	}
	s.initClouds()
	return s
}

// initClouds creates the initial cloud set based on cloud cover.
func (s *CloudScene) initClouds() {
	// Determine number of clouds based on cover (2-4)
	numClouds := 2 + (s.cloudCover / 50) // 0-49: 2, 50-99: 3, 100: 4
	if numClouds > 4 {
		numClouds = 4
	}

	s.clouds = make([]Cloud, 0, numClouds)
	for i := 0; i < numClouds; i++ {
		s.clouds = append(s.clouds, s.createCloud(true))
	}
}

// createCloud creates a new cloud with random position and speed.
// If randomX is true, place cloud at random X; otherwise at left edge (off-screen).
func (s *CloudScene) createCloud(randomX bool) Cloud {
	// Select sprite based on cloud cover
	var sprite []string
	if s.cloudCover < 30 {
		sprite = cloudSmall
	} else if s.cloudCover < 70 {
		sprite = cloudMedium
	} else {
		sprite = cloudLarge
	}

	// Random Y position in top portion of animation area
	maxY := s.height/3 - len(sprite)
	if maxY < 0 {
		maxY = 0
	}
	y := rand.Intn(maxY + 1)

	// Random X position
	var x float64
	if randomX {
		x = rand.Float64() * float64(s.width)
	} else {
		x = float64(-len(sprite[0]))
	}

	// Random speed (0.1-0.3)
	speed := 0.1 + rand.Float64()*0.2

	return Cloud{
		X:      x,
		Y:      y,
		Speed:  speed,
		Sprite: sprite,
	}
}

// Update advances the cloud animation by one frame.
func (s *CloudScene) Update() {
	for i := range s.clouds {
		s.clouds[i].X += s.clouds[i].Speed

		// Wrap clouds that have moved off the right edge
		spriteWidth := len(s.clouds[i].Sprite[0])
		if s.clouds[i].X > float64(s.width) {
			s.clouds[i].X = float64(-spriteWidth)
			// Randomize Y position on wrap
			maxY := s.height/3 - len(s.clouds[i].Sprite)
			if maxY < 0 {
				maxY = 0
			}
			s.clouds[i].Y = rand.Intn(maxY + 1)
		}
	}
}

// Render returns the cloud scene as a string for the given dimensions.
func (s *CloudScene) Render(width, height int) string {
	s.width = width
	s.height = height

	// Create 2D buffer for top third of screen
	animHeight := height / 3
	if animHeight < 5 {
		animHeight = 5
	}
	buffer := make([][]rune, animHeight)
	for i := range buffer {
		buffer[i] = make([]rune, width)
		for j := range buffer[i] {
			buffer[i][j] = ' '
		}
	}

	// Draw each cloud sprite at its position
	for _, cloud := range s.clouds {
		startX := int(cloud.X)
		for row, line := range cloud.Sprite {
			y := cloud.Y + row
			if y < 0 || y >= animHeight {
				continue
			}
			for col, ch := range line {
				x := startX + col
				if x >= 0 && x < width && ch != ' ' {
					buffer[y][x] = ch
				}
			}
		}
	}

	// Convert buffer to string with color
	var sb strings.Builder
	var color lipgloss.Color
	if s.isDay {
		color = lipgloss.Color("250") // Light gray for day
	} else {
		color = lipgloss.Color("240") // Darker gray for night
	}
	style := lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: string(color), Dark: string(color)})

	for _, line := range buffer {
		sb.WriteString(style.Render(string(line)))
		sb.WriteRune('\n')
	}

	return sb.String()
}

// Resize handles terminal resize events.
func (s *CloudScene) Resize(width, height int) {
	s.width = width
	s.height = height
}

// SetWeather updates the weather data for the scene.
func (s *CloudScene) SetWeather(weather *domain.Weather) {
	if weather == nil {
		return
	}
	oldCover := s.cloudCover
	s.cloudCover = weather.CloudCover
	s.isDay = weather.IsDay

	// Adjust number of clouds if cover changed significantly
	if abs(s.cloudCover-oldCover) > 30 {
		s.initClouds()
	}
}

// abs returns the absolute value of an int.
func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
