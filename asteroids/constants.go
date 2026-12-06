package main

const (
	ScreenWidth  = 800 //1024
	ScreenHeight = 600 //768

	// Ship physics
	ShipRotateSpeed = 0.065 // radians per tick
	ShipThrust      = 0.08
	ShipMaxSpeed    = 7.0
	ShipDrag        = 0.993

	// Ship sprite dimensions (matches small_ship_*.png)
	ShipSpriteW = 48
	ShipSpriteH = 32

	// How many ticks between shots
	ShipFireCooldown = 25

	// Ticks of invincibility after spawning
	ShipInvincibleTicks = 180

	// How long the thruster animation frame holds
	ThrusterFrameTicks = 6

	// Bullet
	BulletSpeed    = 8.0
	BulletLifetime = 55 // ticks

	// Asteroid radii — used for collision and spawn logic
	AsteroidRadiusLarge  = 36.0
	AsteroidRadiusMedium = 20.0
	AsteroidRadiusSmall  = 12.0

	// How many large asteroids start on level 1
	BaseAsteroidCount = 1

	// Score values
	ScoreLarge  = 20
	ScoreMedium = 50
	ScoreSmall  = 100

	// Lives
	StartingLives     = 3
	ExtraLifeInterval = 10_000 // bonus life every N points
)
