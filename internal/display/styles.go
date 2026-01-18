package display

import "github.com/charmbracelet/lipgloss"

// Style definitions using AdaptiveColor to respect terminal theme.
// Per CONTEXT.md: "honor terminal defaults, minimal color overrides"
var (
	// TitleStyle for section headers - bold with adaptive foreground.
	TitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.AdaptiveColor{Light: "235", Dark: "252"})

	// TemperatureStyle for temperature display - bold, slightly emphasized.
	TemperatureStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.AdaptiveColor{Light: "202", Dark: "214"})

	// SubtleStyle for secondary information - muted color.
	SubtleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.AdaptiveColor{Light: "245", Dark: "242"})

	// BoxStyle for section containers - rounded border with minimal foreground override.
	BoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.AdaptiveColor{Light: "240", Dark: "250"}).
			Padding(1, 2)

	// ConditionStyle for weather condition text.
	ConditionStyle = lipgloss.NewStyle().
			Foreground(lipgloss.AdaptiveColor{Light: "237", Dark: "250"})
)
