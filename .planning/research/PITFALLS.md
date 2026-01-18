# Pitfalls Research: wx

**Project:** wx - CLI weather app for Linux
**Researched:** 2026-01-18
**Confidence:** HIGH (verified via multiple sources)

---

## API Pitfalls

### Critical: UK-Specific API Transition

**What goes wrong:** The Met Office DataPoint API is being retired on **1 December 2025**. Many UK-focused weather projects built on DataPoint are now scrambling for alternatives.

**Why it happens:** Met Office deprecated their free consumer API. There is no direct like-for-like replacement.

**Consequences:** Applications built on DataPoint will break. The replacement (Weather DataHub) has different API structure and may require registration.

**Prevention:**
- Do NOT build on Met Office DataPoint
- Use Open-Meteo's UKMO API integration (free, no API key) which combines UK Met Office data with global models
- Note: Open-Meteo UKMO data has ~4 hour delay vs real-time

**Detection:** Early warning signs include API deprecation notices, community discussions about migration

**Phase mapping:** Address in Phase 1 (core weather fetching)

**Sources:** [Met Office DataPoint Retirement FAQs](https://www.metoffice.gov.uk/services/data/datapoint/datapoint-retirement-faqs), [Open-Meteo UK Met Office API](https://open-meteo.com/en/docs/ukmo-api)

---

### High: Rate Limiting Mismanagement

**What goes wrong:** CLI apps that query on every keystroke, refresh too aggressively, or don't cache responses hit rate limits and get blocked.

**Why it happens:**
- Weather data updates infrequently (1-6 hours for most models)
- Developers assume "real-time" updates are needed
- No local caching implemented
- Running at top of the hour when everyone else does

**Consequences:**
- API blocks (temporary or permanent)
- Unexpected billing if using pay-per-call APIs
- Poor UX when API unavailable

**Prevention:**
1. Cache responses locally - weather data is valid for 10-60 minutes minimum
2. OpenWeatherMap: 60 calls/min max, 1000/day free. Update no more than once per 10 minutes per location
3. Open-Meteo: 10,000 calls/day free, no API key needed
4. Avoid scheduling refreshes at :00 - use :06 or similar offset
5. Implement exponential backoff on failures
6. Show "last updated" timestamp so users know data freshness

**Detection:** Monitor API response headers for rate limit info; track 429 responses

**Phase mapping:** Address in Phase 1 (implement caching from the start)

**Sources:** [Xweather Rate Limiting](https://www.xweather.com/docs/weather-api/getting-started/rate-limiting), [OpenWeatherMap FAQ](https://openweathermap.org/faq)

---

### Medium: API Response Inconsistency

**What goes wrong:** Different API endpoints return inconsistent data for the same location, especially "feels like" temperature.

**Why it happens:**
- Different models have different calculation methods
- Format parameters may use different underlying data sources
- Location resolution varies (city center vs. station location)

**Consequences:** Users see different temperatures in different views, eroding trust

**Prevention:**
- Use a single API endpoint consistently
- Document which model/source you're using
- Don't mix data sources for the same display

**Detection:** Compare values from different endpoints during testing

**Sources:** [wttr.in GitHub Issues](https://github.com/chubin/wttr.in/issues/705)

---

### Medium: Weather Model Limitations

**What goes wrong:** Forecasts are inaccurate, especially for microclimates, coastal areas, and mountainous regions.

**Why it happens:**
- Models update every 6-12 hours
- Resolution varies (2km UKV vs 10km global)
- Complex terrain creates microclimates models can't capture

**Consequences:** Users blame your app when forecasts are wrong

**Prevention:**
- Show data source attribution clearly
- Display forecast confidence/probability where available
- Consider showing multiple model outputs for important decisions
- For UK, prefer UKV (2km) over global models (10km)

**Detection:** Compare forecasts to actual conditions over time

**Sources:** [Weather Forecasting Truth](https://weatherandclimateexpert.com/why-your-weather-app-might-be-wrong-the-truth-about-weather-forecasting/)

---

## Terminal Animation Pitfalls

### Critical: Flickering on Screen Updates

**What goes wrong:** Animation flickers visibly, especially on Windows Terminal and when running intensive updates. This was severe enough that Claude Code had to rewrite their entire terminal rendering system to reduce flickering by 85%.

**Why it happens:**
- Terminal doesn't support synchronized output escape sequences
- Partial screen updates are visible between frames
- Windows Terminal doesn't implement ESC [?2026h/l (synchronized output)
- Excessive redraws between meaningful changes

**Consequences:** Unusable animation; motion sickness-inducing UX; users disable animation

**Prevention:**
1. Use synchronized output sequences (DECSET 2026) where supported
2. Buffer complete frames before flushing to terminal
3. Use Bubble Tea's framerate-based renderer (default 60fps, configurable)
4. Detect terminal capability and fall back gracefully
5. Implement frame diffing - only update changed regions
6. Consider separate code paths for terminals with/without sync support

**Detection:** Test on: Windows Terminal, tmux, SSH sessions, various terminal emulators

**Phase mapping:** Critical for animation phase - build detection/fallback from the start

**Sources:** [Windows Terminal Issue #18825](https://github.com/microsoft/terminal/issues/18825), [Claude Code Terminal Flickering Fix](https://www.threads.com/@boris_cherny/post/DSZbZatiIvJ), [Synchronized Updates Spec](https://gitlab.com/gnachman/iterm2/-/wikis/synchronized-updates-spec)

---

### High: Frame Rate Performance Issues

**What goes wrong:** Animations consume excessive CPU/GPU, causing lag and battery drain.

**Why it happens:**
- Default 60fps rendering even for static content
- String concatenation in render loops (`s += "A"`)
- Non-GPU-accelerated terminals struggle
- No frame skipping when behind

**Consequences:** Hot laptops, spinning fans, bad reviews

**Prevention:**
1. Use `strings.Builder` not string concatenation in render loops
2. Configure appropriate FPS for content type (animations may only need 15-30fps)
3. Consider `WithFPS()` option in Bubble Tea to reduce default
4. Implement idle detection - reduce frame rate when content static
5. Test on low-end hardware

**Detection:** Monitor CPU usage during animation; test on older terminals

**Phase mapping:** Address when implementing animation phase

**Sources:** [Bubble Tea Performance Discussion](https://github.com/charmbracelet/bubbletea/discussions/1052), [Bubble Tea FPS Issue #577](https://github.com/charmbracelet/bubbletea/issues/577)

---

### High: Unicode/ASCII Character Compatibility

**What goes wrong:** Weather symbols, box-drawing characters, or Unicode art display as garbage or wrong characters on some terminals.

**Why it happens:**
- Different terminals use different encodings (UTF-8 vs CP437 vs Windows-1252)
- Fonts may lack specific Unicode characters
- Emoji rendering varies wildly
- Historical ANSI art uses CP437, modern terminals expect UTF-8

**Consequences:** Broken visuals on user's terminal; unprofessional appearance

**Prevention:**
1. Detect terminal encoding capabilities
2. Provide ASCII-only fallback mode
3. Test on multiple terminals: xterm, gnome-terminal, Windows Terminal, macOS Terminal
4. Use [cross-platform-terminal-characters](https://github.com/ehmicky/cross-platform-terminal-characters) as reference
5. Avoid exotic Unicode for critical information
6. Consider shipping multiple character sets and auto-detecting

**Detection:** Test on fresh installs, different OSes, SSH sessions

**Phase mapping:** Address in ASCII art phase - build detection from the start

**Sources:** [HyFetch Unicode Issue](https://github.com/hykilpikonna/hyfetch/issues/293), [ASCII Art Unicode](https://blog.helftone.com/ascii-art-unicode/)

---

### Medium: Terminal Multiplexer Issues

**What goes wrong:** App breaks or looks wrong inside tmux, screen, or SSH sessions.

**Why it happens:**
- TERM variable set to "screen" or "tmux" loses capability info
- Color support detection fails
- Copy/paste behavior differs
- Synchronized output may not pass through

**Consequences:** Power users (who use tmux/screen) can't use your app

**Prevention:**
1. Test explicitly in tmux and screen
2. Handle TERM=screen* and TERM=tmux* cases
3. Consider checking TMUX/STY environment variables
4. Use tmux-256color or screen-256color terminfo when appropriate
5. Document known limitations

**Detection:** Run test suite inside tmux/screen; test SSH access

**Phase mapping:** Include in TUI testing from Phase 2 onwards

**Sources:** [tmux FAQ](https://github.com/tmux/tmux/wiki/FAQ), [tmux ArchWiki](https://wiki.archlinux.org/title/Tmux)

---

## Geolocation Pitfalls

### High: IP Geolocation Inaccuracy

**What goes wrong:** User's location detected incorrectly, showing weather for wrong city/region.

**Why it happens:**
- IP geolocation is only ~80-90% accurate at city level, ~60-70% globally
- VPN usage grew 41% between 2023-2025
- Corporate networks route through central locations
- Mobile networks use distant IP pools
- ISPs reassign IP blocks

**Consequences:** Wrong weather displayed; users confused; trust lost

**Prevention:**
1. ALWAYS allow manual location override (city name, coordinates)
2. Display detected location prominently so user can verify
3. Cache last-known-good location
4. Support multiple location services as fallback
5. Consider browser-based geolocation for web version (more accurate)
6. For UK focus: IP geolocation is generally more accurate in smaller countries

**Detection:** Test with VPNs; test on mobile networks; verify against actual location

**Phase mapping:** Address in Phase 1 - location input must work without IP geolocation

**Sources:** [MaxMind Geolocation Accuracy](https://support.maxmind.com/hc/en-us/articles/4407630607131-Geolocation-Accuracy), [IP Geolocation 2025](https://myipdoctor.com/blog/ip-geolocation-accuracy-2025-how-precise-is-location-tracking/)

---

### Medium: Privacy Concerns

**What goes wrong:** Users uncomfortable with location tracking; app stores location history that becomes liability.

**Why it happens:**
- IP-based geolocation feels "creepy" to some users
- Location history is high-value target for hackers
- Over-collection of data (precise location when city-level would suffice)

**Consequences:** Privacy-conscious users won't use app; potential GDPR issues; data breach liability

**Prevention:**
1. Be transparent: show exactly what location data is used
2. Use city-level precision only (don't store exact coordinates)
3. Don't persist location history
4. Offer privacy-focused mode: manual location only, no auto-detect
5. Document data handling in README

**Detection:** Privacy review; check what data persists between sessions

**Phase mapping:** Address in Phase 1 - bake privacy into design

**Sources:** [Privacy Challenges in Geolocation](https://www.iplocation.net/addressing-privacy-challenges-in-mobile-apps-utilizing-geolocation-data)

---

### Low: Fallback Chain Failures

**What goes wrong:** Location detection fails entirely, app crashes or shows error.

**Why it happens:**
- IP geolocation service down
- Network offline
- All services rate-limited

**Consequences:** App unusable; poor first-run experience

**Prevention:**
1. Implement fallback chain: IP geolocation -> cached location -> manual entry prompt
2. Never crash on location failure
3. Cache successful location detection
4. Graceful degradation: "Location unknown - please enter city name"

**Detection:** Test with network disabled; test with mock failing services

**Phase mapping:** Address in Phase 1

---

## TUI/Interactive Mode Pitfalls

### High: Terminal Resize Crashes

**What goes wrong:** App crashes or corrupts display when terminal is resized.

**Why it happens:**
- SIGWINCH signal not handled properly
- Race condition between resize and redraw
- Historical issue in go-tty: "panic: send on closed channel"

**Consequences:** Users can't resize terminal; app crashes during normal use

**Prevention:**
1. Handle SIGWINCH signal properly (Bubble Tea handles this automatically)
2. Test aggressive resize scenarios
3. Debounce resize events
4. Ensure render loop handles size changes gracefully

**Detection:** Rapidly resize terminal while app running; test minimize/maximize

**Phase mapping:** Address in TUI phase

**Sources:** [go-tty SIGWINCH Issue](https://github.com/mattn/go-tty/issues/19), [Tinybox SIGWINCH handling](https://github.com/nyangkosense/tinybox)

---

### Medium: TTY Requirement Issues

**What goes wrong:** App fails when stdin is not a TTY (piped input, cron jobs, CI/CD).

**Why it happens:**
- Raw mode requires TTY
- Key reading requires interactive terminal
- Live reload tools don't work with TUI apps

**Consequences:** Can't pipe output; can't run in scripts; CI/CD fails

**Prevention:**
1. Detect non-TTY mode and switch to simple text output
2. Provide `--no-interactive` or `--format=json` flags
3. Support piped output for scripting: `wx --format=json | jq`
4. Consider separate modes: interactive TUI vs. one-shot output

**Detection:** Test `wx | cat`, `echo | wx`, running from cron

**Phase mapping:** Consider in Phase 2 when building TUI

**Sources:** [Bubble Tea tips](https://leg100.github.io/en/posts/building-bubbletea-programs/)

---

### Medium: Debug Logging Difficulty

**What goes wrong:** Can't debug TUI apps because stdout is occupied by the UI.

**Why it happens:**
- TUI controls stdout
- print statements corrupt display
- Standard debugging workflow broken

**Consequences:** Difficult to develop and debug; slower development cycle

**Prevention:**
1. Use Bubble Tea's `LogToFile` from the start
2. Set up file-based logging infrastructure early
3. Use delve in headless mode for debugging
4. Consider a debug pane/overlay in the TUI itself

**Detection:** Try to add debug logging during development

**Phase mapping:** Set up logging infrastructure in Phase 1

**Sources:** [Bubble Tea debugging tips](https://packagemain.tech/p/terminal-ui-bubble-tea)

---

## Distribution Pitfalls

### Medium: CGO Cross-Compilation Pain

**What goes wrong:** Can't easily build binaries for all platforms; different behavior on different platforms.

**Why it happens:**
- CGO_ENABLED default varies (on for host, off for cross-compile)
- Native DNS resolution and system certificates use CGO
- Cross-compilation requires platform-specific toolchains

**Consequences:** Linux binary works differently than macOS binary; can't build for Windows easily

**Prevention:**
1. Explicitly set CGO_ENABLED=0 for all builds if possible
2. If CGO required, use xgo or goreleaser-cross Docker images
3. Use zig as C compiler for easier cross-compilation
4. Test binaries on actual target platforms, not just cross-compiled

**Detection:** Compare behavior across platforms; test release binaries

**Phase mapping:** Address when setting up CI/CD

**Sources:** [GoReleaser CGO Cross-Compilation](https://goreleaser.com/cookbooks/cgo-and-crosscompiling/), [Go Cross-Compilation](https://ecostack.dev/posts/go-and-cgo-cross-compilation/)

---

### Low: Binary Size Bloat

**What goes wrong:** Binary grows large with dependencies; slow downloads; embedded devices can't run it.

**Why it happens:**
- Go binaries include runtime
- Debug symbols included by default
- Unused code not stripped

**Consequences:** Slow installs; can't run on resource-constrained systems

**Prevention:**
1. Use `-ldflags="-s -w"` to strip debug info
2. Use `upx` for binary compression (optional, may affect startup time)
3. Audit dependencies - fewer is better
4. Consider tinygo for extreme size constraints (but limited compatibility)

**Detection:** Check binary size; compare to similar tools

**Phase mapping:** Address when setting up build system

**Sources:** [Go Compilation Optimization](https://jsschools.com/golang/go-compilation-optimization-master-techniques-to-/)

---

## Prevention Strategies Summary

### Phase 1: Foundation

| Pitfall | Prevention Action |
|---------|-------------------|
| UK API retirement | Use Open-Meteo, not Met Office DataPoint |
| Rate limiting | Implement caching from day 1; respect rate limits |
| IP geolocation accuracy | Support manual location override; show detected location |
| Privacy | City-level precision only; no history storage |
| Debug logging | Set up file-based logging infrastructure |

### Phase 2: TUI Development

| Pitfall | Prevention Action |
|---------|-------------------|
| Terminal resize | Use Bubble Tea (handles SIGWINCH); test resize scenarios |
| TTY requirements | Detect non-TTY; provide non-interactive mode |
| Multiplexer issues | Test in tmux/screen; handle TERM correctly |

### Phase 3: Animation

| Pitfall | Prevention Action |
|---------|-------------------|
| Flickering | Use synchronized output; buffer frames; test widely |
| Performance | strings.Builder; appropriate FPS; idle detection |
| Character compatibility | Detect capabilities; ASCII fallback mode |

### Phase 4: Distribution

| Pitfall | Prevention Action |
|---------|-------------------|
| CGO issues | Set CGO_ENABLED=0; use xgo if CGO needed |
| Binary size | Strip debug info; audit dependencies |

---

## Testing Checklist

Before each release, verify these scenarios:

### Terminal Environments
- [ ] Native Linux terminal (xterm, gnome-terminal)
- [ ] Windows Terminal
- [ ] macOS Terminal.app and iTerm2
- [ ] Inside tmux session
- [ ] Inside screen session
- [ ] Over SSH connection
- [ ] SSH + tmux combination

### Stress Tests
- [ ] Rapid terminal resize
- [ ] Long-running animation (30+ minutes)
- [ ] Network disconnection mid-request
- [ ] API rate limit hit (mock 429 responses)

### Edge Cases
- [ ] Non-TTY input (`echo | wx`)
- [ ] Piped output (`wx | cat`)
- [ ] VPN active (location accuracy)
- [ ] Minimal terminal (80x24)
- [ ] Very large terminal (300+ columns)

---

## Sources

### API & Weather Data
- [Met Office DataPoint Retirement FAQs](https://www.metoffice.gov.uk/services/data/datapoint/datapoint-retirement-faqs)
- [Open-Meteo UK Met Office API](https://open-meteo.com/en/docs/ukmo-api)
- [Open-Meteo Pricing](https://open-meteo.com/en/pricing)
- [OpenWeatherMap FAQ](https://openweathermap.org/faq)
- [Xweather Rate Limiting](https://www.xweather.com/docs/weather-api/getting-started/rate-limiting)
- [wttr.in GitHub Issues](https://github.com/chubin/wttr.in/issues)

### Terminal & Animation
- [Windows Terminal Flickering Issue #18825](https://github.com/microsoft/terminal/issues/18825)
- [Claude Code Terminal Flickering](https://www.threads.com/@boris_cherny/post/DSZbZatiIvJ)
- [Synchronized Updates Spec](https://gitlab.com/gnachman/iterm2/-/wikis/synchronized-updates-spec)
- [Bubble Tea GitHub](https://github.com/charmbracelet/bubbletea)
- [Bubble Tea Performance Discussion](https://github.com/charmbracelet/bubbletea/discussions/1052)
- [Cross-Platform Terminal Characters](https://github.com/ehmicky/cross-platform-terminal-characters)
- [tmux FAQ](https://github.com/tmux/tmux/wiki/FAQ)

### Geolocation
- [MaxMind Geolocation Accuracy](https://support.maxmind.com/hc/en-us/articles/4407630607131-Geolocation-Accuracy)
- [IP Geolocation 2025](https://myipdoctor.com/blog/ip-geolocation-accuracy-2025-how-precise-is-location-tracking/)
- [Privacy Challenges in Geolocation](https://www.iplocation.net/addressing-privacy-challenges-in-mobile-apps-utilizing-geolocation-data)

### Distribution
- [GoReleaser CGO Cross-Compilation](https://goreleaser.com/cookbooks/cgo-and-crosscompiling/)
- [Go Cross-Compilation with CGO](https://ecostack.dev/posts/go-and-cgo-cross-compilation/)
