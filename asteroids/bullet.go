package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// Bullet is a projectile fired by the player.
type Bullet struct {
	Body
	Lifetime int // ticks remaining before despawn
}

// NewBullet creates a bullet at pos travelling in the direction of angle.
func NewBullet(pos Vec2, angle float64) *Bullet {
	return &Bullet{
		Pos: pos,
		Vel: Vec2{
			X: math.Cos(angle) * BulletSpeed,
			Y: math.Sin(angle) * BulletSpeed,
		},
		Lifetime: BulletLifetime,
	}
}

// Update moves the bullet and decrements its lifetime.
// Returns false when the bullet should be removed.
func (b *Bullet) Update() bool {
	b.Tick()
	b.Lifetime--
	return b.Lifetime > 0
}

// Draw renders the bullet sprite centred on its position.
func (b *Bullet) Draw(screen *ebiten.Image, assets *Assets) {
	b.DrawSprite(screen, assets.Bullet)
}
