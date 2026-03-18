package main

import "math"

const (
	ScreenWidth  = 1024
	ScreenHeight = 768

	// Ship physics
	ShipRotateSpeed = 0.065 // radians per tick
	ShipThrust      = 0.18
	ShipMaxSpeed    = 7.0
	ShipDrag        = 0.985

	// Ship sprite dimensions (matches small_ship_*.png)
	ShipSpriteW = 48
	ShipSpriteH = 32

	// How many ticks between shots
	ShipFireCooldown = 15

	// Ticks of invincibility after spawning
	ShipInvincibleTicks = 180

	// How long the thruster animation frame holds
	ThrusterFrameTicks = 6

	// Bullet
	BulletSpeed    = 12.0
	BulletLifetime = 65 // ticks

	// Asteroid radii — used for collision and spawn logic
	AsteroidRadiusLarge  = 36.0
	AsteroidRadiusMedium = 20.0
	AsteroidRadiusSmall  = 12.0

	// How many large asteroids start on level 1
	BaseAsteroidCount = 3

	// Score values
	ScoreLarge  = 20
	ScoreMedium = 50
	ScoreSmall  = 100

	// Lives
	StartingLives     = 3
	ExtraLifeInterval = 10_000 // bonus life every N points
)

// Vec2 is a simple 2-D vector used throughout the game.
type Vec2 struct {
	X, Y float64
}

func (v Vec2) Add(other Vec2) Vec2 {
	return Vec2{v.X + other.X, v.Y + other.Y}
}

func (v Vec2) Scale(s float64) Vec2 {
	return Vec2{v.X * s, v.Y * s}
}

func (v Vec2) Length() float64 {
	return math.Sqrt(v.X*v.X + v.Y*v.Y)
}

func (v Vec2) Normalize() Vec2 {
	l := v.Length()
	if l == 0 {
		return Vec2{}
	}
	return Vec2{v.X / l, v.Y / l}
}

// wrap keeps a coordinate inside the play field by wrapping around edges.
func wrap(val, max float64) float64 {
	if val < 0 {
		return val + max
	}
	if val >= max {
		return val - max
	}
	return val
}

// AsteroidSize distinguishes the three asteroid tiers.
type AsteroidSize int

const (
	AsteroidLarge AsteroidSize = iota
	AsteroidMedium
	AsteroidSmall
)

// GameState is the top-level state machine for the game loop.
type GameState int

const (
	StateTitleScreen GameState = iota
	StatePlaying
	StatePlayerDead  // brief pause before respawn
	StateGameOver
	StateLevelClear  // brief fanfare before next level
)
