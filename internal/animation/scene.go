package animation

import "github.com/lrabbets/wx/internal/domain"

// Scene defines the interface for weather animation scenes.
// Each weather condition (rain, snow, clouds, sun) implements this interface.
type Scene interface {
	// Update advances the animation by one frame.
	Update()

	// Render returns the scene as a string for the given dimensions.
	Render(width, height int) string

	// Resize handles terminal resize events.
	Resize(width, height int)

	// SetWeather updates the weather data for the scene.
	SetWeather(weather *domain.Weather)
}
