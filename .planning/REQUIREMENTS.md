# Requirements: wx

**Defined:** 2025-01-18
**Core Value:** Show weather beautifully in the terminal with animated ASCII visuals that bring conditions to life.

## v1 Requirements

### Core Display

- [ ] **DISP-01**: Display current temperature with feels-like
- [ ] **DISP-02**: Display current conditions (sunny, cloudy, rainy, etc.)
- [ ] **DISP-03**: Display humidity percentage
- [ ] **DISP-04**: Display wind speed, gusts, and direction
- [ ] **DISP-05**: Display precipitation chance and amount
- [ ] **DISP-06**: Display UV index
- [ ] **DISP-07**: Display sunrise and sunset times
- [ ] **DISP-08**: Support metric and imperial unit toggle
- [ ] **DISP-09**: Polished visual styling with colors and clean layout

### Location

- [ ] **LOC-01**: Auto-detect location via IP geolocation
- [ ] **LOC-02**: Support manual location specification (city name or coordinates)
- [ ] **LOC-03**: Config file for default location override (~/.config/wx)

### Forecast

- [ ] **FCST-01**: Display multi-day forecast (5-7 days)
- [ ] **FCST-02**: Display hourly forecast with navigation
- [ ] **FCST-03**: Show summary for rest of today

### Animation

- [ ] **ANIM-01**: Animated rain scene (drops falling)
- [ ] **ANIM-02**: Animated snow scene (flakes drifting)
- [ ] **ANIM-03**: Animated cloud scene (clouds floating)
- [ ] **ANIM-04**: Animated sun scene (rays pulsing/moving)
- [ ] **ANIM-05**: Smooth 60fps-feeling rendering without flicker
- [ ] **ANIM-06**: Animation adapts to current weather conditions

### Interactive Mode

- [ ] **INT-01**: Interactive TUI for exploring weather data
- [ ] **INT-02**: Keyboard navigation (arrow keys, vim-like bindings)
- [ ] **INT-03**: Browse hourly forecast interactively
- [ ] **INT-04**: Browse daily forecast interactively

### Output Modes

- [ ] **OUT-01**: Non-interactive mode via flag (print current weather and exit)
- [ ] **OUT-02**: One-liner mode for shell prompts and status bars

### Distribution

- [ ] **DIST-01**: Single binary distribution (no runtime dependencies)
- [ ] **DIST-02**: Documentation (README, usage examples)
- [ ] **DIST-03**: Easy installation method

## v2 Requirements

### Enhanced Location

- **LOC-04**: Saved favorite locations with quick-switch
- **LOC-05**: Search locations by name with autocomplete

### Enhanced Output

- **OUT-03**: JSON output mode for scripting
- **OUT-04**: Live/watch mode with auto-refresh

### Enhanced Display

- **DISP-10**: Air quality index
- **DISP-11**: Weather alerts display (read-only, no push notifications)

## Out of Scope

| Feature | Reason |
|---------|--------|
| Weather alerts/notifications | Scope creep, users have phones for alerts |
| Multiple weather providers | Adds complexity, Open-Meteo is sufficient |
| Historical weather data | Different product category |
| Weather maps/radar | ASCII maps illegible, terminal wrong medium |
| Desktop notifications | Terminal app shouldn't spawn desktop notifications |
| GUI wrapper | Dilutes CLI focus |
| User accounts/sync | Massive scope increase, local config only |
| Windows/macOS support | Linux-first for v1 |

## Traceability

| Requirement | Phase | Status |
|-------------|-------|--------|
| DISP-01 | TBD | Pending |
| DISP-02 | TBD | Pending |
| DISP-03 | TBD | Pending |
| DISP-04 | TBD | Pending |
| DISP-05 | TBD | Pending |
| DISP-06 | TBD | Pending |
| DISP-07 | TBD | Pending |
| DISP-08 | TBD | Pending |
| DISP-09 | TBD | Pending |
| LOC-01 | TBD | Pending |
| LOC-02 | TBD | Pending |
| LOC-03 | TBD | Pending |
| FCST-01 | TBD | Pending |
| FCST-02 | TBD | Pending |
| FCST-03 | TBD | Pending |
| ANIM-01 | TBD | Pending |
| ANIM-02 | TBD | Pending |
| ANIM-03 | TBD | Pending |
| ANIM-04 | TBD | Pending |
| ANIM-05 | TBD | Pending |
| ANIM-06 | TBD | Pending |
| INT-01 | TBD | Pending |
| INT-02 | TBD | Pending |
| INT-03 | TBD | Pending |
| INT-04 | TBD | Pending |
| OUT-01 | TBD | Pending |
| OUT-02 | TBD | Pending |
| DIST-01 | TBD | Pending |
| DIST-02 | TBD | Pending |
| DIST-03 | TBD | Pending |

**Coverage:**
- v1 requirements: 30 total
- Mapped to phases: 0
- Unmapped: 30 (pending roadmap)

---
*Requirements defined: 2025-01-18*
*Last updated: 2025-01-18 after initial definition*
