# Roadmap: wx

## Overview

This roadmap delivers a terminal weather application with animated ASCII art in 6 phases. We start with foundational data retrieval and location services, build static display, add animation as the core differentiator, layer interactive TUI navigation on top, add script-friendly output modes, and finish with distribution polish. Each phase delivers verifiable capability that enables the next.

## Phases

**Phase Numbering:**
- Integer phases (1, 2, 3): Planned milestone work
- Decimal phases (2.1, 2.2): Urgent insertions (marked with INSERTED)

Decimal phases appear between their surrounding integers in numeric order.

- [x] **Phase 1: Foundation** - Weather data retrieval with location support
- [x] **Phase 2: Static Display** - Complete weather presentation with polished styling
- [x] **Phase 3: Animation** - Weather scenes that respond to conditions
- [ ] **Phase 4: Interactive TUI** - Full keyboard-navigable interface
- [ ] **Phase 5: Output Modes** - Script-friendly output formats
- [ ] **Phase 6: Distribution** - Publishable binary with documentation

## Phase Details

### Phase 1: Foundation
**Goal**: Users can retrieve weather data for their location
**Depends on**: Nothing (first phase)
**Requirements**: LOC-01, LOC-02, LOC-03, OUT-01
**Success Criteria** (what must be TRUE):
  1. Running `wx` detects user's location and displays weather data
  2. Running `wx --location "London"` shows weather for specified city
  3. Config file at ~/.config/wx overrides default location
  4. Non-interactive mode prints weather and exits cleanly
**Plans**: 4 plans

Plans:
- [x] 01-01-PLAN.md — Project setup, Go module, domain types
- [x] 01-02-PLAN.md — Location services (GeoIP, geocoding)
- [x] 01-03-PLAN.md — Weather client and config loading
- [x] 01-04-PLAN.md — CLI integration and end-to-end wiring

### Phase 2: Static Display
**Goal**: Weather data displays beautifully with all information users need
**Depends on**: Phase 1
**Requirements**: DISP-01, DISP-02, DISP-03, DISP-04, DISP-05, DISP-06, DISP-07, DISP-08, DISP-09, FCST-01, FCST-02, FCST-03
**Success Criteria** (what must be TRUE):
  1. Current conditions show temperature, feels-like, humidity, wind, precipitation, UV, and sunrise/sunset
  2. Multi-day forecast displays 5-7 days of upcoming weather
  3. Hourly forecast is visible and navigable
  4. Units toggle between metric and imperial
  5. Display is visually polished with colors and clean layout
**Plans**: 7 plans

Plans:
- [x] 02-01-PLAN.md — Expand domain models for forecast data
- [x] 02-02-PLAN.md — Display foundation (units, styles, layout utilities)
- [x] 02-03-PLAN.md — Expand weather client for forecasts
- [x] 02-04-PLAN.md — ASCII weather icons for all conditions
- [x] 02-05-PLAN.md — Render current conditions with hero display
- [x] 02-06-PLAN.md — Render forecasts (hourly timeline + daily grid)
- [x] 02-07-PLAN.md — CLI integration with --units flag

### Phase 3: Animation
**Goal**: Weather conditions come alive through animated ASCII scenes
**Depends on**: Phase 2
**Requirements**: ANIM-01, ANIM-02, ANIM-03, ANIM-04, ANIM-05, ANIM-06
**Success Criteria** (what must be TRUE):
  1. Rain scene shows drops falling continuously
  2. Snow scene shows flakes drifting downward
  3. Cloud scene shows clouds floating across the display
  4. Sun scene shows rays pulsing or moving
  5. Animation runs smoothly without visible flicker
  6. Current weather conditions determine which animation plays
**Plans**: 4 plans

Plans:
- [x] 03-01-PLAN.md — Animation foundation (Bubbletea model, tick system, particle engine)
- [x] 03-02-PLAN.md — Rain and snow scenes (particle-based precipitation)
- [x] 03-03-PLAN.md — Cloud and sun scenes (floating clouds, pulsing rays)
- [x] 03-04-PLAN.md — Scene factory and CLI integration (--animate flag)

### Phase 4: Interactive TUI
**Goal**: Users can explore weather data with keyboard navigation
**Depends on**: Phase 3
**Requirements**: INT-01, INT-02, INT-03, INT-04
**Success Criteria** (what must be TRUE):
  1. Interactive mode launches with full TUI interface
  2. Arrow keys and vim bindings navigate through views
  3. Hourly forecast scrolls with keyboard controls
  4. Daily forecast browses with keyboard controls
**Plans**: TBD

Plans:
- [ ] 04-01: TBD

### Phase 5: Output Modes
**Goal**: wx integrates with shell prompts and status bars
**Depends on**: Phase 4
**Requirements**: OUT-02
**Success Criteria** (what must be TRUE):
  1. One-liner mode outputs single line suitable for shell prompts
  2. Output is machine-parseable for status bar integration
**Plans**: TBD

Plans:
- [ ] 05-01: TBD

### Phase 6: Distribution
**Goal**: wx is installable and documented for public use
**Depends on**: Phase 5
**Requirements**: DIST-01, DIST-02, DIST-03
**Success Criteria** (what must be TRUE):
  1. Single binary runs without runtime dependencies
  2. README documents installation and usage
  3. Easy installation method exists (script, package, or release download)
**Plans**: TBD

Plans:
- [ ] 06-01: TBD

## Progress

**Execution Order:**
Phases execute in numeric order: 1 -> 1.1 -> 1.2 -> 2 -> 2.1 -> 3 -> ...

| Phase | Plans Complete | Status | Completed |
|-------|----------------|--------|-----------|
| 1. Foundation | 4/4 | Complete | 2026-01-18 |
| 2. Static Display | 7/7 | Complete | 2026-01-18 |
| 3. Animation | 4/4 | Complete | 2026-01-18 |
| 4. Interactive TUI | 0/TBD | Not started | - |
| 5. Output Modes | 0/TBD | Not started | - |
| 6. Distribution | 0/TBD | Not started | - |
