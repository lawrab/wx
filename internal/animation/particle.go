package animation

// Particle represents a single animated particle (raindrop, snowflake, etc.).
type Particle struct {
	X, Y   float64 // Position (floats for sub-character movement)
	VX, VY float64 // Velocity
	Char   rune    // Display character
	Life   int     // Frames remaining
}

// Update applies velocity to position and decrements life.
func (p *Particle) Update() {
	p.X += p.VX
	p.Y += p.VY
	p.Life--
}

// IsAlive returns true if the particle has remaining life.
func (p *Particle) IsAlive() bool {
	return p.Life > 0
}

// Emitter spawns and manages particles within a region.
type Emitter struct {
	Particles   []*Particle
	Width       int     // Spawn region width
	Height      int     // Spawn region height
	Rate        float64 // Particles per frame
	accumulator float64 // Accumulator for fractional spawning
}

// NewEmitter creates a new particle emitter for the given dimensions.
func NewEmitter(width, height int, rate float64) *Emitter {
	return &Emitter{
		Particles: make([]*Particle, 0, 100),
		Width:     width,
		Height:    height,
		Rate:      rate,
	}
}

// Update spawns new particles based on rate, updates all particles,
// and culls dead ones.
func (e *Emitter) Update() {
	// Accumulate spawn rate
	e.accumulator += e.Rate

	// Note: Actual particle spawning is delegated to specific scene
	// implementations that know how to create particles with appropriate
	// characteristics (velocity, char, life, etc.)

	// Update all particles
	for _, p := range e.Particles {
		p.Update()
	}

	// Cull dead particles
	alive := e.Particles[:0]
	for _, p := range e.Particles {
		if p.IsAlive() {
			alive = append(alive, p)
		}
	}
	e.Particles = alive
}

// Resize updates the spawn bounds for terminal resize.
func (e *Emitter) Resize(width, height int) {
	e.Width = width
	e.Height = height
}

// RenderToBuffer places all particles into a 2D rune buffer.
// The buffer must be pre-allocated with dimensions [height][width].
func (e *Emitter) RenderToBuffer(buffer [][]rune) {
	if len(buffer) == 0 {
		return
	}
	height := len(buffer)
	width := len(buffer[0])

	for _, p := range e.Particles {
		x, y := int(p.X), int(p.Y)
		if x >= 0 && x < width && y >= 0 && y < height {
			buffer[y][x] = p.Char
		}
	}
}

// SpawnCount returns the number of particles to spawn and resets the accumulator.
// Scene implementations call this to determine how many particles to create.
func (e *Emitter) SpawnCount() int {
	count := int(e.accumulator)
	e.accumulator -= float64(count)
	return count
}

// AddParticle adds a particle to the emitter.
func (e *Emitter) AddParticle(p *Particle) {
	e.Particles = append(e.Particles, p)
}
