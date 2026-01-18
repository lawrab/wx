// Package display provides terminal rendering for weather data.
package display

import "github.com/lrabbets/wx/internal/domain"

// Icon dimensions - all icons have consistent size
const (
	IconWidth  = 15
	IconHeight = 5
)

// Weather icons - ASCII art representations of weather conditions
// Each icon is exactly IconHeight lines, each line exactly IconWidth characters

// Day icons
var iconClearDay = []string{
	`    \   /      `,
	`     .-.       `,
	`  - (   ) -    `,
	`     '-'       `,
	`    /   \      `,
}

var iconClearNight = []string{
	`     *   .     `,
	`    .-.        `,
	`   (   )  *    `,
	`    '-'        `,
	`  *     .      `,
}

var iconPartlyCloudyDay = []string{
	`   \  /        `,
	` _ /"".-.      `,
	`   \_(   ).    `,
	`   /(___(__)   `,
	`               `,
}

var iconPartlyCloudyNight = []string{
	`     *         `,
	` _ /"". *      `,
	`   \_(   ).    `,
	`   /(___(__)   `,
	`      *        `,
}

var iconCloudy = []string{
	`               `,
	`    .--.       `,
	` .-(    ).     `,
	`(___.__)__)    `,
	`               `,
}

var iconFog = []string{
	`               `,
	`_ - _ - _ -    `,
	` _ - _ - _     `,
	`_ - _ - _ -    `,
	`               `,
}

var iconDrizzle = []string{
	`    .--.       `,
	` .-(    ).     `,
	`(___.__)__)    `,
	`  ' ' ' '      `,
	` ' ' ' '       `,
}

var iconRain = []string{
	`    .--.       `,
	` .-(    ).     `,
	`(___.__)__)    `,
	` ,,,,,,,,      `,
	`,,,,,,,,,,     `,
}

var iconFreezingRain = []string{
	`    .--.       `,
	` .-(    ).     `,
	`(___.__)__)    `,
	` ,',',','      `,
	`*'*'*'*'*      `,
}

var iconSnow = []string{
	`    .--.       `,
	` .-(    ).     `,
	`(___.__)__)    `,
	` * * * * *     `,
	`* * * * * *    `,
}

var iconShowers = []string{
	`_'/"".-.       `,
	` ,\_(   ).     `,
	`  /(___(__)    `,
	`   ' ' ' '     `,
	`  ' ' ' '      `,
}

var iconThunderstorm = []string{
	`    .--.       `,
	` .-(    ).     `,
	`(___.__)__)    `,
	` ///_\\        `,
	` /_\\//        `,
}

// allIcons contains all icon definitions for validation.
// Map keys are descriptive names for error messages.
var allIcons = map[string][]string{
	"ClearDay":          iconClearDay,
	"ClearNight":        iconClearNight,
	"PartlyCloudyDay":   iconPartlyCloudyDay,
	"PartlyCloudyNight": iconPartlyCloudyNight,
	"Cloudy":            iconCloudy,
	"Fog":               iconFog,
	"Drizzle":           iconDrizzle,
	"Rain":              iconRain,
	"FreezingRain":      iconFreezingRain,
	"Snow":              iconSnow,
	"Showers":           iconShowers,
	"Thunderstorm":      iconThunderstorm,
}

func init() {
	// Validate all icons have correct dimensions
	for name, icon := range allIcons {
		if len(icon) != IconHeight {
			panic("icon " + name + " has wrong height: expected " +
				string(rune('0'+IconHeight)) + " lines")
		}
		for i, line := range icon {
			if len(line) != IconWidth {
				panic("icon " + name + " line " + string(rune('0'+i)) +
					" has wrong width: expected " + string(rune('0'+IconWidth/10)) +
					string(rune('0'+IconWidth%10)) + " chars, got " +
					string(rune('0'+len(line)/10)) + string(rune('0'+len(line)%10)))
			}
		}
	}
}

// GetConditionName returns a human-readable name for the weather condition.
func GetConditionName(condition domain.Condition) string {
	switch condition {
	case domain.ConditionClear:
		return "Clear"
	case domain.ConditionPartlyCloudy:
		return "Partly Cloudy"
	case domain.ConditionCloudy:
		return "Cloudy"
	case domain.ConditionFog:
		return "Fog"
	case domain.ConditionDrizzle:
		return "Drizzle"
	case domain.ConditionRain:
		return "Rain"
	case domain.ConditionFreezingRain:
		return "Freezing Rain"
	case domain.ConditionSnow:
		return "Snow"
	case domain.ConditionShowers:
		return "Showers"
	case domain.ConditionThunderstorm:
		return "Thunderstorm"
	default:
		return "Unknown"
	}
}

// GetWeatherIcon returns the ASCII art icon for the given condition and time of day.
// Returns a slice of strings, each representing one line of the icon.
func GetWeatherIcon(condition domain.Condition, isDay bool) []string {
	switch condition {
	case domain.ConditionClear:
		if isDay {
			return iconClearDay
		}
		return iconClearNight
	case domain.ConditionPartlyCloudy:
		if isDay {
			return iconPartlyCloudyDay
		}
		return iconPartlyCloudyNight
	case domain.ConditionCloudy:
		return iconCloudy
	case domain.ConditionFog:
		return iconFog
	case domain.ConditionDrizzle:
		return iconDrizzle
	case domain.ConditionRain:
		return iconRain
	case domain.ConditionFreezingRain:
		return iconFreezingRain
	case domain.ConditionSnow:
		return iconSnow
	case domain.ConditionShowers:
		return iconShowers
	case domain.ConditionThunderstorm:
		return iconThunderstorm
	default:
		return iconClearDay
	}
}
