package scenes

import (
	"github.com/lrabbets/wx/internal/animation"
	"github.com/lrabbets/wx/internal/domain"
)

// NewScene creates the appropriate scene based on weather condition.
// It maps weather conditions to their corresponding animation scenes.
func NewScene(condition domain.Condition, isDay bool, cloudCover int) animation.Scene {
	switch condition {
	case domain.ConditionRain, domain.ConditionShowers, domain.ConditionDrizzle:
		return NewRainScene()
	case domain.ConditionSnow, domain.ConditionFreezingRain:
		return NewSnowScene()
	case domain.ConditionCloudy, domain.ConditionFog:
		return NewCloudScene(cloudCover, isDay)
	case domain.ConditionPartlyCloudy:
		// Partly cloudy: clouds with sun/moon in background
		return NewCloudScene(cloudCover, isDay)
	case domain.ConditionClear:
		return NewSunScene(isDay)
	case domain.ConditionThunderstorm:
		// Thunderstorm: rain with occasional flash (future enhancement)
		return NewRainScene()
	default:
		return NewSunScene(isDay)
	}
}
