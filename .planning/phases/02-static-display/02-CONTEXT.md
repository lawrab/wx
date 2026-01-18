# Phase 2: Static Display - Context

**Gathered:** 2026-01-18
**Status:** Ready for planning

<domain>
## Phase Boundary

Display weather data beautifully with all information users need. Current conditions (temperature, feels-like, humidity, wind, precipitation, UV, sunrise/sunset), multi-day forecast (5-7 days), hourly forecast, unit toggle (metric/imperial), and polished visual styling with colors and clean layout.

Animation is Phase 3. Interactive TUI navigation is Phase 4. This phase delivers static display only.

</domain>

<decisions>
## Implementation Decisions

### Layout structure
- Adaptive layout: single column on narrow terminals, two columns when space allows
- Claude decides the breakpoint width based on content fit
- Comfortable vertical spacing: 2 blank lines between sections
- Section borders/boxes: Claude decides what fits the aesthetic

### Data formatting
- Temperature: degree symbol with unit letter (72°F / 22°C)
- Time format: follow system locale (12-hour or 24-hour)
- Wind format: Claude decides a clear format
- Decimal precision: context-dependent (whole numbers for temp, decimals where precision matters like UV index)

### Visual styling
- Color approach: honor terminal defaults, minimal color overrides
- ASCII art icons: yes, detailed multi-line ASCII drawings for weather conditions
- ASCII art position: hero position at top — first thing you see
- Text emphasis: large/prominent ASCII-style numbers for temperature

### Forecast presentation
- Hourly forecast: horizontal timeline layout (hours as columns)
- Hours to show: Claude decides a sensible default based on terminal width
- Daily forecast format: Claude decides to match hourly layout style
- Daily forecast content: Claude balances density with readability

### Claude's Discretion
- Exact breakpoint width for two-column layout
- Section border style (boxed, divider lines, or headers only)
- Wind display format
- Number of hours in hourly forecast
- Daily forecast layout and detail level
- Forecast information density

</decisions>

<specifics>
## Specific Ideas

- Large ASCII art weather icon should be the hero element — what you see first
- Temperature should be rendered in large ASCII-art-style numbers, prominent
- Respect terminal color defaults — don't override user's carefully crafted terminal theme
- Horizontal timeline for hourly gives a "glanceable" feel, like weather apps

</specifics>

<deferred>
## Deferred Ideas

None — discussion stayed within phase scope

</deferred>

---

*Phase: 02-static-display*
*Context gathered: 2026-01-18*
