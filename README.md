# wx

A terminal weather application for Linux with animated ASCII art scenes.

![Go](https://img.shields.io/badge/Go-1.24-00ADD8?style=flat&logo=go)
![Platform](https://img.shields.io/badge/Platform-Linux-FCC624?style=flat&logo=linux)
![License](https://img.shields.io/badge/License-MIT-green.svg)

## Overview

wx brings weather conditions to life in your terminal through smooth ASCII animations—rain falling, snow drifting, clouds floating, and sun rays pulsing. It combines beautiful visuals with comprehensive weather data, all without requiring an API key.

## Features

- **Animated Weather Scenes** — Rain, snow, clouds, and sun with smooth 30fps rendering
- **Current Conditions** — Temperature, feels-like, humidity, wind, UV index, sunrise/sunset
- **Forecasts** — Multi-day and hourly forecast views
- **Smart Location** — Automatic IP geolocation or manual city/coordinates
- **Zero Config** — Works out of the box with no API keys required
- **Fast Startup** — Single binary, instant launch

## Installation

### From Source

```bash
git clone https://github.com/lrabbets/wx.git
cd wx
go build -o wx ./cmd/wx
```

Move the binary to your PATH:

```bash
sudo mv wx /usr/local/bin/
```

### Requirements

- Go 1.24+ (for building)
- Linux (v1 target platform)

## Usage

```bash
# Current weather with automatic location detection
wx

# Animated weather scene
wx --animate

# Specify location by city name
wx --location "London"
wx -l "New York"

# Specify location by coordinates
wx --location "51.5,-0.1"

# Use imperial units
wx --units imperial
wx -u imperial
```

### Flags

| Flag | Short | Description |
|------|-------|-------------|
| `--location` | `-l` | Location (city name or lat,lon) |
| `--units` | `-u` | Units: `metric` or `imperial` |
| `--animate` | `-a` | Show animated weather scene |
| `--help` | `-h` | Show help |

## Configuration

wx uses XDG Base Directory conventions. Create a config file at:

```
~/.config/wx/config.toml
```

Example configuration:

```toml
[location]
latitude = 51.5
longitude = -0.1

units = "metric"
```

**Location Priority:** CLI flag → positional argument → config file → IP geolocation

## How It Works

wx uses the [Open-Meteo API](https://open-meteo.com/) for weather data, which:
- Requires no API key
- Includes Met Office data for UK accuracy
- Provides current conditions and forecasts

Location detection uses [ip-api.com](http://ip-api.com/) for IP geolocation and Open-Meteo's geocoding for city name resolution.

## Project Structure

```
wx/
├── cmd/wx/              # Application entry point
├── internal/
│   ├── animation/       # Animation engine and scenes
│   │   └── scenes/      # Rain, snow, clouds, sun
│   ├── cli/             # Command-line interface
│   ├── config/          # Configuration loading
│   ├── display/         # Weather display rendering
│   ├── domain/          # Core data types
│   ├── location/        # Location services
│   └── weather/         # Weather API client
├── go.mod
└── go.sum
```

## Development Status

Currently in active development. Phases 1-3 complete (Foundation, Static Display, Animation).

Upcoming:
- Phase 4: Interactive TUI with keyboard navigation
- Phase 5: Output modes (one-liner for shell prompts)
- Phase 6: Distribution and packaging

## Contributing

Contributions are welcome! Please feel free to submit issues and pull requests.

## License

MIT License - see [LICENSE](LICENSE) for details.
