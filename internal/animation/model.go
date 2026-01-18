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

// View renders the current animation frame with weather summary bar at bottom.
func (m Model) View() string {
	if m.scene == nil {
		return ""
	}

	// Reserve 2 lines at bottom: 1 for separator, 1 for summary
	animHeight := m.height - 2
	if animHeight < 1 {
		animHeight = 1
	}

	// Render animation in the available space
	animation := m.scene.Render(m.width, animHeight)

	// Create weather summary line
	summaryLine := m.renderWeatherSummary()

	// Combine animation with summary bar at bottom
	return m.renderWithSummaryBar(animation, summaryLine, animHeight)
}

// renderWeatherSummary creates a single-line weather summary for the bottom bar.
func (m Model) renderWeatherSummary() string {
	if m.weather == nil {
		return ""
	}

	w := m.weather

	// Style definitions
	locationStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.AdaptiveColor{Light: "235", Dark: "252"})

	tempStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.AdaptiveColor{Light: "202", Dark: "214"})

	subtleStyle := lipgloss.NewStyle().
		Foreground(lipgloss.AdaptiveColor{Light: "245", Dark: "242"})

	// Build components
	locationStr := buildLocationString(m.location)
	tempStr := display.FormatTemperature(w.Temperature, m.units)
	conditionName := display.GetConditionName(w.Condition)
	windDir := degreeToDirection(w.WindDirection)
	windStr := fmt.Sprintf("Wind %s %s", display.FormatWindSpeed(w.WindSpeed, m.units), windDir)

	// Compose single line: Location · Temp Condition · Wind · [q to exit]
	separator := subtleStyle.Render(" · ")
	exitHint := subtleStyle.Render("[q to exit]")

	return " " + locationStyle.Render(locationStr) + separator +
		tempStyle.Render(tempStr) + " " + conditionName + separator +
		subtleStyle.Render(windStr) + separator +
		exitHint
}

// renderWithSummaryBar combines animation with a summary bar at the bottom.
func (m Model) renderWithSummaryBar(animation, summaryLine string, animHeight int) string {
	// Split animation into lines
	animLines := strings.Split(animation, "\n")

	// Ensure we have exactly animHeight lines for animation
	for len(animLines) < animHeight {
		animLines = append(animLines, strings.Repeat(" ", m.width))
	}
	if len(animLines) > animHeight {
		animLines = animLines[:animHeight]
	}

	// Create separator line
	separatorStyle := lipgloss.NewStyle().
		Foreground(lipgloss.AdaptiveColor{Light: "245", Dark: "240"})
	separator := separatorStyle.Render(strings.Repeat("─", m.width))

	// Combine: animation + separator + summary
	result := strings.Join(animLines, "\n")
	result += "\n" + separator
	result += "\n" + summaryLine

	return result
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
