package animation

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/lrabbets/wx/internal/display"
	"github.com/lrabbets/wx/internal/domain"
)

// Model is the Bubbletea model for weather animations.
type Model struct {
	weather    *domain.Weather   // Current weather data
	location   *domain.Location  // Location information
	units      display.Units     // Display units
	scene      Scene             // Active weather scene
	width      int               // Terminal width
	height     int               // Terminal height
	frameCount int               // Animation frame counter
}

// NewModel creates a new animation model with the given weather data, location, units, and scene.
func NewModel(weather *domain.Weather, location *domain.Location, units display.Units, scene Scene) Model {
	return Model{
		weather:  weather,
		location: location,
		units:    units,
		scene:    scene,
	}
}

// Init initializes the model and starts the animation tick loop.
func (m Model) Init() tea.Cmd {
	return tick()
}

// Update handles messages and updates the model state.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		if m.scene != nil {
			m.scene.Resize(msg.Width, msg.Height)
		}

	case tickMsg:
		m.frameCount++
		if m.scene != nil {
			m.scene.Update()
		}
		return m, tick()
	}

	return m, nil
}

// View renders the current animation frame with weather info overlay.
func (m Model) View() string {
	if m.scene == nil {
		return ""
	}

	// Render animation background
	animation := m.scene.Render(m.width, m.height)

	// Create weather info overlay
	weatherInfo := m.renderWeatherInfo()

	// Overlay weather info on top of animation
	return m.overlayWeatherInfo(animation, weatherInfo)
}

// renderWeatherInfo creates a compact weather info display.
func (m Model) renderWeatherInfo() string {
	if m.weather == nil {
		return ""
	}

	w := m.weather

	// Build location string
	locationStr := buildLocationString(m.location)

	// Format temperature
	tempStr := display.FormatTemperature(w.Temperature, m.units)

	// Get condition name
	conditionName := display.GetConditionName(w.Condition)

	// Build the info panel
	// Style definitions for the overlay
	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.AdaptiveColor{Light: "235", Dark: "252"})

	tempStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.AdaptiveColor{Light: "202", Dark: "214"})

	subtleStyle := lipgloss.NewStyle().
		Foreground(lipgloss.AdaptiveColor{Light: "245", Dark: "242"})

	// Create content lines
	var lines []string

	// Location
	lines = append(lines, titleStyle.Render(locationStr))

	// Temperature (large)
	lines = append(lines, tempStyle.Render(tempStr))

	// Feels like
	feelsLikeStr := fmt.Sprintf("Feels like %s", display.FormatTemperature(w.FeelsLike, m.units))
	lines = append(lines, subtleStyle.Render(feelsLikeStr))

	// Condition
	lines = append(lines, conditionName)

	// Wind
	windDir := degreeToDirection(w.WindDirection)
	windStr := fmt.Sprintf("Wind: %s %s", display.FormatWindSpeed(w.WindSpeed, m.units), windDir)
	lines = append(lines, subtleStyle.Render(windStr))

	// Humidity
	humidityStr := fmt.Sprintf("Humidity: %s", display.FormatHumidity(w.Humidity))
	lines = append(lines, subtleStyle.Render(humidityStr))

	// Add exit hint at bottom
	lines = append(lines, "")
	lines = append(lines, subtleStyle.Render("Press 'q' to exit"))

	return strings.Join(lines, "\n")
}

// overlayWeatherInfo places weather info in top-left corner over the animation.
func (m Model) overlayWeatherInfo(animation, weatherInfo string) string {
	if weatherInfo == "" {
		return animation
	}

	// Split both into lines
	animLines := strings.Split(animation, "\n")
	infoLines := strings.Split(weatherInfo, "\n")

	// Ensure animation has enough lines
	for len(animLines) < m.height {
		animLines = append(animLines, strings.Repeat(" ", m.width))
	}

	// Padding from edges
	const paddingTop = 1
	const paddingLeft = 2

	// Overlay info lines onto animation
	for i, infoLine := range infoLines {
		animLineIdx := paddingTop + i
		if animLineIdx >= len(animLines) {
			break
		}

		// Get the animation line
		animLine := animLines[animLineIdx]

		// Ensure animation line is wide enough
		for len(animLine) < m.width {
			animLine += " "
		}

		// Replace portion of animation line with info
		// We need to handle ANSI codes carefully
		// For simplicity, pad left and place info, then add rest of animation
		result := strings.Repeat(" ", paddingLeft) + infoLine

		// Calculate visible width of result (accounting for ANSI codes)
		resultWidth := lipgloss.Width(result)
		if resultWidth < len(animLine) {
			// Append remaining animation content
			// Skip the characters we've covered
			remaining := ""
			count := 0
			for _, r := range animLine {
				if count >= resultWidth {
					remaining += string(r)
				}
				count++
			}
			result += remaining
		}

		animLines[animLineIdx] = result
	}

	return strings.Join(animLines, "\n")
}

// buildLocationString creates a display string from a location.
func buildLocationString(loc *domain.Location) string {
	if loc == nil {
		return "Unknown Location"
	}

	locationStr := loc.City
	if loc.Country != "" {
		if locationStr != "" {
			locationStr += ", " + loc.Country
		} else {
			locationStr = loc.Country
		}
	}
	if locationStr == "" {
		locationStr = fmt.Sprintf("%.4f, %.4f", loc.Latitude, loc.Longitude)
	}
	return locationStr
}

// degreeToDirection converts a wind direction in degrees to a cardinal direction.
func degreeToDirection(deg int) string {
	directions := []string{"N", "NNE", "NE", "ENE", "E", "ESE", "SE", "SSE",
		"S", "SSW", "SW", "WSW", "W", "WNW", "NW", "NNW"}

	// Normalize to 0-360
	deg = deg % 360
	if deg < 0 {
		deg += 360
	}

	// Each direction covers 22.5 degrees
	index := int(float64(deg)/22.5+0.5) % 16
	return directions[index]
}
