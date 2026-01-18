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
