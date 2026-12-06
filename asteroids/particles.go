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

// Explode spawns count debris particles centred at pos.
func (ps *ParticleSystem) Explode(pos Vec2, count int) {
	for range count {
		angle := rand.Float64() * math.Pi * 2
		speed := rand.Float64()*3 + 0.5
		life := rand.Intn(25) + 20
		ps.particles = append(ps.particles, &Particle{
			Pos:      pos,
			Vel:      Vec2{math.Cos(angle) * speed, math.Sin(angle) * speed},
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
		p.Vel = p.Vel.Scale(0.95)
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
