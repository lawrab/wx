# wx

## What This Is

A terminal-based weather application for Linux that displays weather information with animated ASCII art. Run `wx` to see current conditions and forecasts with living scenes — rain falling, snow drifting, sun rays pulsing. Supports both interactive exploration and quick-glance modes.

## Core Value

Show weather beautifully in the terminal with animated ASCII visuals that bring conditions to life.

## Requirements

### Validated

(None yet — ship to validate)

### Active

- [ ] Animated ASCII weather scenes (rain, snow, sun, clouds, etc.)
- [ ] Default to current location via IP geolocation
- [ ] Config file override for default location (~/.config/wx)
- [ ] Non-interactive mode via flag (show current weather and exit)
- [ ] Interactive mode with navigation and exploration
- [ ] Current conditions display (temperature, conditions, humidity)
- [ ] Precipitation data (chance, amount, timing)
- [ ] Wind data (speed, gusts, direction)
- [ ] Extended data (UV index, air quality, sunrise/sunset)
- [ ] Hourly forecast view
- [ ] Multi-day forecast view (5-7 days)
- [ ] Search and view other locations
- [ ] Save favorite locations for quick switching
- [ ] Publishable quality (documentation, easy install, polished)

### Out of Scope

- GUI/graphical interface — terminal only
- Windows/macOS support for v1 — Linux first
- Weather alerts/notifications — display only, no push
- Historical weather data — current and forecast only

## Context

- Primary use case is UK weather, so API accuracy for UK/Europe matters
- Built in Go for fast startup, single binary distribution
- Animated ASCII is the differentiator — not just another weather CLI
- Should feel polished enough to publish and share

## Constraints

- **Language**: Go — fast, single binary, great CLI ecosystem
- **Platform**: Linux — primary target for v1
- **API**: Must work well for UK weather (Met Office, Open-Meteo, or similar)
- **Distribution**: Single binary, easy to install

## Key Decisions

| Decision | Rationale | Outcome |
|----------|-----------|---------|
| Go for implementation | Fast startup, single binary, strong CLI ecosystem | — Pending |
| Linux-first | User's primary platform, simplifies v1 scope | — Pending |
| Research UK-optimized weather API | Accuracy matters for primary use case | — Pending |

---
*Last updated: 2025-01-18 after initialization*
