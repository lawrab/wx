package domain

// Location represents a geographic location with coordinates and metadata.
type Location struct {
	Latitude  float64 // Latitude in decimal degrees
	Longitude float64 // Longitude in decimal degrees
	City      string  // City name
	Country   string  // Country name
	Admin1    string  // Region/state/province
	Timezone  string  // IANA timezone identifier
}
