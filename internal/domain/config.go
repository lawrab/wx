package domain

// Config represents the application configuration.
type Config struct {
	Location ConfigLocation `koanf:"location"`
	Units    string         `koanf:"units"` // "metric" or "imperial"
}

// ConfigLocation represents a configured default location.
type ConfigLocation struct {
	Latitude  float64 `koanf:"latitude"`
	Longitude float64 `koanf:"longitude"`
	Name      string  `koanf:"name"`
}
