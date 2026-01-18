package display

import (
	"fmt"
	"strings"
)

// DigitHeight is the height of ASCII art digits in lines.
const DigitHeight = 5

// ASCII art digits - each digit is 5 lines tall
// Digits are designed to be approximately 5 chars wide for readability at a glance

var asciiDigits = map[rune][]string{
	'0': {
		` ___  `,
		`/ _ \ `,
		`| | | `,
		`| |_| `,
		`\___/ `,
	},
	'1': {
		`  _   `,
		` /|   `,
		`  |   `,
		`  |   `,
		` _|_  `,
	},
	'2': {
		` ___  `,
		`|__ \ `,
		`  / / `,
		` / /_ `,
		`|____\`,
	},
	'3': {
		` ___  `,
		`|__ \ `,
		`  _) )`,
		` (__/ `,
		`|___/ `,
	},
	'4': {
		`      `,
		`|  |  `,
		`|__|_ `,
		`   |  `,
		`   |  `,
	},
	'5': {
		` ____ `,
		`| __| `,
		`|__ \ `,
		`   ) )`,
		`|___/ `,
	},
	'6': {
		`  __  `,
		` / /  `,
		`| |_  `,
		`| (_) `,
		` \__/ `,
	},
	'7': {
		`_____ `,
		`   / )`,
		`  / / `,
		` / /  `,
		`/_/   `,
	},
	'8': {
		` ___  `,
		`/ _ \ `,
		`> _ < `,
		`| (_) `,
		`\___/ `,
	},
	'9': {
		` ___  `,
		`/ _ \ `,
		`\_, / `,
		`  / / `,
		` /_/  `,
	},
	'-': {
		`      `,
		`      `,
		` ____ `,
		`      `,
		`      `,
	},
	'°': {
		` _    `,
		`(_)   `,
		`      `,
		`      `,
		`      `,
	},
	'C': {
		` ___  `,
		`/ __| `,
		`| (__ `,
		`| (__ `,
		`\___| `,
	},
	'F': {
		` ____ `,
		`|  __]`,
		`| |_  `,
		`|  _] `,
		`|_|   `,
	},
}

// RenderLargeTemperature renders a temperature value as large ASCII art.
// Returns a slice of strings, one per line.
func RenderLargeTemperature(temp float64, units Units) []string {
	// Format temperature as whole number with unit
	var tempStr string
	if units == Imperial {
		fahrenheit := temp*9/5 + 32
		tempStr = fmt.Sprintf("%.0f°F", fahrenheit)
	} else {
		tempStr = fmt.Sprintf("%.0f°C", temp)
	}

	// Build each line by concatenating digits horizontally
	lines := make([]string, DigitHeight)
	for _, ch := range tempStr {
		digitArt, exists := asciiDigits[ch]
		if !exists {
			// Skip unknown characters
			continue
		}
		for i := 0; i < DigitHeight; i++ {
			lines[i] += digitArt[i]
		}
	}

	return lines
}

// LargeTemperatureString returns the large temperature as a single string
// with newlines, suitable for direct output.
func LargeTemperatureString(temp float64, units Units) string {
	lines := RenderLargeTemperature(temp, units)
	return strings.Join(lines, "\n")
}
