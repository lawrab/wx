package animation

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/lrabbets/wx/internal/domain"
)

// Model is the Bubbletea model for weather animations.
type Model struct {
	weather    *domain.Weather // Current weather data
	scene      Scene           // Active weather scene
	width      int             // Terminal width
	height     int             // Terminal height
	frameCount int             // Animation frame counter
}

// NewModel creates a new animation model with the given weather data and scene.
func NewModel(weather *domain.Weather, scene Scene) Model {
	return Model{
		weather: weather,
		scene:   scene,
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

// View renders the current animation frame.
func (m Model) View() string {
	if m.scene == nil {
		return ""
	}
	return m.scene.Render(m.width, m.height)
}
