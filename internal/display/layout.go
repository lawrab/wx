package display

import (
	"os"

	"golang.org/x/term"
)

// LayoutMode represents the display layout mode based on terminal width.
type LayoutMode int

const (
	// SingleColumn layout for narrow terminals.
	SingleColumn LayoutMode = iota
	// TwoColumn layout when width allows side-by-side content.
	TwoColumn
)

// Layout constants for consistent spacing.
const (
	// SectionSpacing is the number of blank lines between sections.
	// Per CONTEXT.md: "Comfortable vertical spacing: 2 blank lines between sections"
	SectionSpacing = 2

	// DefaultWidth is the fallback terminal width when detection fails.
	DefaultWidth = 80

	// TwoColumnBreakpoint is the minimum width for two-column layout.
	// Per RESEARCH.md: "Start at 100 chars, adjust during implementation"
	TwoColumnBreakpoint = 100
)

// GetTerminalWidth returns the current terminal width.
// Falls back to DefaultWidth if detection fails.
func GetTerminalWidth() int {
	width, _, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil {
		return DefaultWidth
	}
	return width
}

// GetLayoutMode determines the appropriate layout mode for the given width.
func GetLayoutMode(width int) LayoutMode {
	if width >= TwoColumnBreakpoint {
		return TwoColumn
	}
	return SingleColumn
}
