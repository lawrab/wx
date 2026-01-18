package config

import (
	"os"

	"github.com/adrg/xdg"
	"github.com/knadh/koanf/parsers/toml"
	"github.com/knadh/koanf/providers/confmap"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
)

// Config represents the application configuration.
type Config struct {
	Location LocationConfig `koanf:"location"`
	Units    string         `koanf:"units"` // "metric" or "imperial"
}

// LocationConfig represents a configured default location.
type LocationConfig struct {
	Latitude  float64 `koanf:"latitude"`
	Longitude float64 `koanf:"longitude"`
	Name      string  `koanf:"name"`
}

// HasLocation returns true if a default location is configured.
func (c *Config) HasLocation() bool {
	return c.Location.Latitude != 0 || c.Location.Longitude != 0
}

// Load loads configuration from the XDG config file with defaults.
// If no config file exists, returns default configuration.
func Load() (*Config, error) {
	return LoadFromPath("")
}

// LoadFromPath loads configuration from a specific path with defaults.
// If path is empty, uses the XDG config file location.
// If no config file exists at the path, returns default configuration.
func LoadFromPath(path string) (*Config, error) {
	k := koanf.New(".")

	// 1. Load defaults
	if err := k.Load(confmap.Provider(map[string]interface{}{
		"units": "metric",
	}, "."), nil); err != nil {
		return nil, err
	}

	// 2. Determine config path
	configPath := path
	if configPath == "" {
		// Use XDG config location
		var err error
		configPath, err = xdg.SearchConfigFile("wx/config.toml")
		if err != nil {
			// No config file found, return defaults
			var cfg Config
			if err := k.Unmarshal("", &cfg); err != nil {
				return nil, err
			}
			return &cfg, nil
		}
	}

	// 3. Load config file (if exists)
	if _, statErr := os.Stat(configPath); statErr == nil {
		if err := k.Load(file.Provider(configPath), toml.Parser()); err != nil {
			return nil, err
		}
	}

	// 4. Unmarshal to struct
	var cfg Config
	if err := k.Unmarshal("", &cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}
