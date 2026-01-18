package animation

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/lrabbets/wx/internal/display"
	"github.com/lrabbets/wx/internal/domain"
)

// RunParams contains all parameters for running the animation.
type RunParams struct {
	Scene    Scene            // The weather scene to animate
	Weather  *domain.Weather  // Current weather data
	Location *domain.Location // Location information
	Units    display.Units    // Display units
}

// Run starts the weather animation with the given parameters.
// The caller is responsible for creating the appropriate scene.
// Runs the Bubbletea program in alternate screen mode.
func Run(params RunParams) error {
	if params.Scene == nil {
		return fmt.Errorf("no scene provided")
	}
	if params.Weather == nil {
		return fmt.Errorf("no weather data available")
	}

	// Configure scene with weather data
	params.Scene.SetWeather(params.Weather)

	// Create model with weather info for combined display
	model := NewModel(params.Weather, params.Location, params.Units, params.Scene)

	// Create program with alternate screen
	p := tea.NewProgram(
		model,
		tea.WithAltScreen(),
	)

	_, err := p.Run()
	return err
}
