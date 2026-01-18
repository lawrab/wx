//go:build tools
// +build tools

package tools

// This file declares tool dependencies to ensure they stay in go.mod.
// These imports are not used in compilation but keep dependencies tracked.
// See: https://github.com/golang/go/wiki/Modules#how-can-i-track-tool-dependencies-for-a-module

import (
	_ "github.com/adrg/xdg"
	_ "github.com/knadh/koanf/parsers/toml"
	_ "github.com/knadh/koanf/providers/confmap"
	_ "github.com/knadh/koanf/providers/file"
	_ "github.com/knadh/koanf/v2"
	_ "github.com/spf13/cobra"
)
