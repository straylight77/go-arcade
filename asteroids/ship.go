package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// Ship is the player-controlled spacecraft.
type Ship struct {
	Pos      Vec2
	Vel      Vec2
	Angle    float64 // radians; 0 = pointing right
	Radius   float64
	Dead     bool
	Invincible    int // countdown ticks of spawn-protection
	thrusterFrame int // alternates for the thruster animation
}

// NewShip creates a ship centred on the screen.
func NewShip() *Ship {
	return &Ship{
		Pos:    Vec2{ScreenWidth / 2, ScreenHeight / 2},
		Angle:  -math.Pi / 2, // point upward initially
		Radius: 14,
	}
}

// Respawn resets the ship to the centre with invincibility.
func (s *Ship) Respawn() {
	s.Pos = Vec2{ScreenWidth / 2, ScreenHeight / 2}
	s.Vel = Vec2{}
	s.Angle = -math.Pi / 2
	s.Dead = false
	s.Invincible = ShipInvincibleTicks
}

// Update advances ship physics and reads player input.
// Returns a new Bullet if the player fires, or nil.
func (s *Ship) Update() *Bullet {
	if s.Dead {
		return nil
	}

	// --- Rotation ---
	if ebiten.IsKeyPressed(ebiten.KeyArrowLeft) || ebiten.IsKeyPressed(ebiten.KeyA) {
		s.Angle -= ShipRotateSpeed
	}
	if ebiten.IsKeyPressed(ebiten.KeyArrowRight) || ebiten.IsKeyPressed(ebiten.KeyD) {
		s.Angle += ShipRotateSpeed
	}

	// --- Thrust ---
	thrusting := ebiten.IsKeyPressed(ebiten.KeyArrowUp) || ebiten.IsKeyPressed(ebiten.KeyW)
	if thrusting {
		s.Vel.X += math.Cos(s.Angle) * ShipThrust
		s.Vel.Y += math.Sin(s.Angle) * ShipThrust
		s.thrusterFrame++
	} else {
		s.thrusterFrame = 0
	}

	// Clamp speed and apply drag.
	if speed := s.Vel.Length(); speed > ShipMaxSpeed {
		s.Vel = s.Vel.Normalize().Scale(ShipMaxSpeed)
	}
	s.Vel = s.Vel.Scale(ShipDrag)

	// --- Position ---
	s.Pos.X = wrap(s.Pos.X+s.Vel.X, ScreenWidth)
	s.Pos.Y = wrap(s.Pos.Y+s.Vel.Y, ScreenHeight)

	// --- Invincibility countdown ---
	if s.Invincible > 0 {
		s.Invincible--
	}

	// --- Fire ---
	if isJustPressed(ebiten.KeySpace) {
		tip := Vec2{
			X: s.Pos.X + math.Cos(s.Angle)*float64(ShipSpriteW/2),
			Y: s.Pos.Y + math.Sin(s.Angle)*float64(ShipSpriteW/2),
		}
		return NewBullet(tip, s.Angle)
	}

	return nil
}

// Draw renders the ship sprite, blinking when invincible.
func (s *Ship) Draw(screen *ebiten.Image, assets *Assets) {
	if s.Dead {
		return
	}
	// Blink every 6 ticks while invincible.
	if s.Invincible > 0 && (s.Invincible/6)%2 == 0 {
		return
	}

	// Choose thrust-on or thrust-off sprite.
	thrusting := ebiten.IsKeyPressed(ebiten.KeyArrowUp) || ebiten.IsKeyPressed(ebiten.KeyW)
	sprite := assets.ShipOff
	if thrusting && (s.thrusterFrame/ThrusterFrameTicks)%2 == 0 {
		sprite = assets.ShipOn
	}

	w, h := sprite.Bounds().Dx(), sprite.Bounds().Dy()

	op := &ebiten.DrawImageOptions{}
	// Pivot around the sprite centre.
	op.GeoM.Translate(-float64(w)/2, -float64(h)/2)
	op.GeoM.Rotate(s.Angle)
	op.GeoM.Translate(s.Pos.X, s.Pos.Y)
	screen.DrawImage(sprite, op)
}

// IsVulnerable returns true when the ship can be hit.
func (s *Ship) IsVulnerable() bool {
	return !s.Dead && s.Invincible == 0
}
