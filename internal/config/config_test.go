package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDefaults(t *testing.T) {
	// Use LoadFromPath with a non-existent file to test defaults
	cfg, err := LoadFromPath("/nonexistent/path/config.toml")
	if err != nil {
		t.Fatalf("LoadFromPath() error: %v", err)
	}

	if cfg.Units != "metric" {
		t.Errorf("Units = %q, want %q", cfg.Units, "metric")
	}

	if cfg.HasLocation() {
		t.Error("HasLocation() = true, want false")
	}
}

func TestLoadFromFile(t *testing.T) {
	// Create temp config directory
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.toml")

	// Write test config
	configContent := `
units = "imperial"

[location]
latitude = 51.5074
longitude = -0.1278
name = "London"
`
	if err := os.WriteFile(configPath, []byte(configContent), 0644); err != nil {
		t.Fatalf("failed to write config: %v", err)
	}

	// Use LoadFromPath directly with the test config
	cfg, err := LoadFromPath(configPath)
	if err != nil {
		t.Fatalf("LoadFromPath() error: %v", err)
	}

	if cfg.Units != "imperial" {
		t.Errorf("Units = %q, want %q", cfg.Units, "imperial")
	}

	if !cfg.HasLocation() {
		t.Error("HasLocation() = false, want true")
	}

	if cfg.Location.Latitude != 51.5074 {
		t.Errorf("Latitude = %f, want %f", cfg.Location.Latitude, 51.5074)
	}

	if cfg.Location.Longitude != -0.1278 {
		t.Errorf("Longitude = %f, want %f", cfg.Location.Longitude, -0.1278)
	}

	if cfg.Location.Name != "London" {
		t.Errorf("Name = %q, want %q", cfg.Location.Name, "London")
	}
}

func TestHasLocation(t *testing.T) {
	tests := []struct {
		name string
		cfg  Config
		want bool
	}{
		{
			name: "no location",
			cfg:  Config{},
			want: false,
		},
		{
			name: "latitude only",
			cfg:  Config{Location: LocationConfig{Latitude: 51.5}},
			want: true,
		},
		{
			name: "longitude only",
			cfg:  Config{Location: LocationConfig{Longitude: -0.1}},
			want: true,
		},
		{
			name: "both coordinates",
			cfg:  Config{Location: LocationConfig{Latitude: 51.5, Longitude: -0.1}},
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.cfg.HasLocation(); got != tt.want {
				t.Errorf("HasLocation() = %v, want %v", got, tt.want)
			}
		})
	}
}
