package main

const (
	ScreenWidth  = 800 //1024
	ScreenHeight = 600 //768

	// Ship physics
	ShipRotateSpeed = 0.0767 // radians per tick (≈180°/s)
	ShipThrust      = 0.054  // 0.08
	ShipMaxSpeed    = 7.0
	ShipDrag        = 0.996 // only apply drag when not thrusting

	// Ship sprite dimensions (matches small_ship_*.png)
	ShipSpriteW = 48
	ShipSpriteH = 32

	// How many ticks between shots
	ShipFireCooldown = 25

	// Ticks of invincibility after spawning
	ShipInvincibleTicks = 180

	// Bullet
	BulletSpeed      = 6.41  // px/tick — arcade: 63 units/update ≈ ship top speed
	BulletMaxSpeed   = 11.29 // px/tick — arcade: ±111 per-axis cap after adding ship velocity
	BulletLifetime   = 69    // ticks   — arcade: 18 steps × every 4th update ≈ 1.15 s
	MaxPlayerBullets = 4     // arcade: 4 shot slots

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
