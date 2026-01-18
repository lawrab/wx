package animation

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/lrabbets/wx/internal/domain"
)

// Run starts the weather animation with the given scene and weather data.
// The caller is responsible for creating the appropriate scene.
// Runs the Bubbletea program in alternate screen mode.
func Run(scene Scene, weather *domain.Weather) error {
	if scene == nil {
		return fmt.Errorf("no scene provided")
	}
	if weather == nil {
		return fmt.Errorf("no weather data available")
	}

	// Configure scene with weather data
	scene.SetWeather(weather)

	// Create model
	model := NewModel(weather, scene)

	// Create program with alternate screen
	p := tea.NewProgram(
		model,
		tea.WithAltScreen(),
	)

	_, err := p.Run()
	return err
}
