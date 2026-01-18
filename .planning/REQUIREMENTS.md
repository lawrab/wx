# Requirements: wx

**Defined:** 2025-01-18
**Core Value:** Show weather beautifully in the terminal with animated ASCII visuals that bring conditions to life.

## v1 Requirements

### Core Display

- [x] **DISP-01**: Display current temperature with feels-like
- [x] **DISP-02**: Display current conditions (sunny, cloudy, rainy, etc.)
- [x] **DISP-03**: Display humidity percentage
- [x] **DISP-04**: Display wind speed, gusts, and direction
- [x] **DISP-05**: Display precipitation chance and amount
- [x] **DISP-06**: Display UV index
- [x] **DISP-07**: Display sunrise and sunset times
- [x] **DISP-08**: Support metric and imperial unit toggle
- [x] **DISP-09**: Polished visual styling with colors and clean layout

### Location

- [x] **LOC-01**: Auto-detect location via IP geolocation
- [x] **LOC-02**: Support manual location specification (city name or coordinates)
- [x] **LOC-03**: Config file for default location override (~/.config/wx)

### Forecast

- [x] **FCST-01**: Display multi-day forecast (5-7 days)
- [x] **FCST-02**: Display hourly forecast with navigation
- [x] **FCST-03**: Show summary for rest of today

### Animation

- [x] **ANIM-01**: Animated rain scene (drops falling)
- [x] **ANIM-02**: Animated snow scene (flakes drifting)
- [x] **ANIM-03**: Animated cloud scene (clouds floating)
- [x] **ANIM-04**: Animated sun scene (rays pulsing/moving)
- [x] **ANIM-05**: Smooth 60fps-feeling rendering without flicker
- [x] **ANIM-06**: Animation adapts to current weather conditions

### Interactive Mode

- [ ] **INT-01**: Interactive TUI for exploring weather data
- [ ] **INT-02**: Keyboard navigation (arrow keys, vim-like bindings)
- [ ] **INT-03**: Browse hourly forecast interactively
- [ ] **INT-04**: Browse daily forecast interactively

### Output Modes

- [x] **OUT-01**: Non-interactive mode via flag (print current weather and exit)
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
| DISP-01 | Phase 2 | Complete |
| DISP-02 | Phase 2 | Complete |
| DISP-03 | Phase 2 | Complete |
| DISP-04 | Phase 2 | Complete |
| DISP-05 | Phase 2 | Complete |
| DISP-06 | Phase 2 | Complete |
| DISP-07 | Phase 2 | Complete |
| DISP-08 | Phase 2 | Complete |
| DISP-09 | Phase 2 | Complete |
| LOC-01 | Phase 1 | Complete |
| LOC-02 | Phase 1 | Complete |
| LOC-03 | Phase 1 | Complete |
| FCST-01 | Phase 2 | Complete |
| FCST-02 | Phase 2 | Complete |
| FCST-03 | Phase 2 | Complete |
| ANIM-01 | Phase 3 | Complete |
| ANIM-02 | Phase 3 | Complete |
| ANIM-03 | Phase 3 | Complete |
| ANIM-04 | Phase 3 | Complete |
| ANIM-05 | Phase 3 | Complete |
| ANIM-06 | Phase 3 | Complete |
| INT-01 | Phase 4 | Pending |
| INT-02 | Phase 4 | Pending |
| INT-03 | Phase 4 | Pending |
| INT-04 | Phase 4 | Pending |
| OUT-01 | Phase 1 | Complete |
| OUT-02 | Phase 5 | Pending |
| DIST-01 | Phase 6 | Pending |
| DIST-02 | Phase 6 | Pending |
| DIST-03 | Phase 6 | Pending |

**Coverage:**
- v1 requirements: 30 total
- Mapped to phases: 30
- Unmapped: 0

---
*Requirements defined: 2025-01-18*
*Last updated: 2026-01-18 after roadmap creation*
