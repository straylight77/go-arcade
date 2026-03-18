package main

import (
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
)

// Particle is a single piece of debris from an explosion.
// It is rendered using the debris sprite (bullet2) with fading alpha.
type Particle struct {
	Pos      Vec2
	Vel      Vec2
	Lifetime int
	MaxLife  int
	angle    float64 // visual rotation of the sprite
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
			angle:    rand.Float64() * math.Pi * 2,
		})
	}
}

// Update advances all particles and removes dead ones.
func (ps *ParticleSystem) Update() {
	var live []*Particle
	for _, p := range ps.particles {
		p.Pos.X += p.Vel.X
		p.Pos.Y += p.Vel.Y
		p.Vel = p.Vel.Scale(0.95)
		p.angle += 0.15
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

	w, h := assets.Bounds().Dx(), assets.Bounds().Dy()
	hw, hh := float64(w)/2, float64(h)/2

	for _, p := range ps.particles {
		alpha := float32(p.Lifetime) / float32(p.MaxLife)

		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(-hw, -hh)
		op.GeoM.Rotate(p.angle)
		op.GeoM.Translate(p.Pos.X, p.Pos.Y)
		op.ColorScale.Scale(1, 1, 1, alpha)
		screen.DrawImage(assets, op)
	}
}
