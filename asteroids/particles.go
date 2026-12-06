package main

import (
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
)

// Particle is a single piece of debris from an explosion.
// It is rendered using the debris sprite (bullet2) with fading alpha.
type Particle struct {
	Body
	Lifetime int
	MaxLife  int
}

// ParticleSystem manages a pool of active particles.
type ParticleSystem struct {
	particles []*Particle
}

// Explode spawns count debris particles at pos in an evenly spaced ring.
// baseSpeed is px/second and baseLife is seconds; each is jittered 0.2–1.8x.
func (ps *ParticleSystem) Explode(pos Vec2, count int, baseSpeed, baseLife float64) {
	for i := range count {
		angle := float64(i) / float64(count) * 2 * math.Pi // even ring
		speed := baseSpeed / 60 * (0.2 + rand.Float64()*1.6)
		life := max(int(baseLife*60*(0.2+rand.Float64()*1.6)), 1)
		ps.particles = append(ps.particles, &Particle{
			Pos:      pos,
			Vel:      Vec2{math.Cos(angle) * speed, math.Sin(angle) * speed},
			Angle:    angle,
			Lifetime: life,
			MaxLife:  life,
		})
	}
}

// Update advances all particles and removes dead ones.
func (ps *ParticleSystem) Update() {
	var live []*Particle
	for _, p := range ps.particles {
		p.Tick()
		p.Lifetime--
		if p.Lifetime > 0 {
			live = append(live, p)
		}
	}
	ps.particles = live
}

// Draw renders all particles using the debris sprite, fading out over lifetime.
func (ps *ParticleSystem) Draw(screen *ebiten.Image, assets *ebiten.Image) {
	if len(ps.particles) == 0 {
		return
	}

	for _, p := range ps.particles {
		a := float32(p.Lifetime) / float32(p.MaxLife)
		alpha := a * a // fade away smoothly
		p.drawSprite(screen, assets, alpha)
	}
}

func (ps *ParticleSystem) Count() int {
	return len(ps.particles)
}
