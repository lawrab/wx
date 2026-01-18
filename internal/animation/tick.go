// Package animation provides terminal animation for weather scenes using Bubbletea.
package animation

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

const targetFPS = 30
const frameDuration = time.Second / targetFPS

// tickMsg signals a new animation frame.
type tickMsg time.Time

// tick returns a command that fires tickMsg at the target frame rate.
func tick() tea.Cmd {
	return tea.Tick(frameDuration, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}
