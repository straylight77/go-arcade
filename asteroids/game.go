package main

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	// Ticks to pause on each transitional screen before continuing.
	deadPauseTicks       = 120
	levelClearPauseTicks = 150
)

// GameState is the top-level state machine for the game loop.
type GameState int

const (
	StateTitleScreen GameState = iota
	StatePlaying
	StatePlayerDead // brief pause before respawn
	StateGameOver
	StateLevelClear // brief fanfare before next level
)

// Game holds all mutable game state and implements ebiten.Game.
type Game struct {
	assets    *Assets
	state     GameState
	pauseTick int // countdown used in transitional states

	ship      *Ship
	bullets   []*Bullet
	asteroids []*Asteroid
	particles *ParticleSystem

	score         int
	level         int
	lives         int
	nextExtraLife int // score threshold for the next bonus life
	fireCooldown  int // ticks until the ship may fire again

	// fireCooldown is per-game, not per-ship, so rapid re-presses don't bypass it.
}

// NewGame allocates a fresh Game and loads assets.
func NewGame() *Game {
	g := &Game{
		assets:    LoadAssets(),
		particles: &ParticleSystem{},
	}
	g.goToTitle()
	return g
}

// ---------- ebiten.Game interface --------------------------------------------

// Update is called every tick (60 Hz by default).
func (g *Game) Update() error {
	updateInput()

	switch g.state {
	case StateTitleScreen:
		g.updateTitle()
	case StatePlaying:
		g.updatePlaying()
	case StatePlayerDead:
		g.updatePlayerDead()
	case StateGameOver:
		g.updateGameOver()
	case StateLevelClear:
		g.updateLevelClear()
	}
	return nil
}

// Draw renders the current frame.
func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.Black)

	switch g.state {
	case StateTitleScreen:
		g.drawTitle(screen)
	case StatePlaying, StatePlayerDead:
		g.drawPlaying(screen)
	case StateGameOver:
		g.drawGameOver(screen)
	case StateLevelClear:
		g.drawPlaying(screen)
		DrawLevelClear(screen, g.assets, g.level)
	}
}

// Layout returns the fixed logical screen size.
func (g *Game) Layout(_, _ int) (int, int) {
	return ScreenWidth, ScreenHeight
}

// ---------- state transitions ------------------------------------------------

func (g *Game) goToTitle() {
	g.state = StateTitleScreen
	// Spawn a few drifting asteroids as a backdrop.
	g.asteroids = make([]*Asteroid, 5)
	for i := range g.asteroids {
		g.asteroids[i] = SpawnLargeAsteroid()
	}
}

func (g *Game) startGame() {
	g.score = 0
	g.lives = StartingLives
	g.level = 0
	g.nextExtraLife = ExtraLifeInterval
	g.fireCooldown = 0
	g.ship = NewShip()
	g.bullets = nil
	g.asteroids = nil
	g.particles = &ParticleSystem{}
	g.startLevel()
}

func (g *Game) startLevel() {
	g.bullets = nil
	count := BaseAsteroidCount + g.level
	g.asteroids = make([]*Asteroid, 0, count)
	for range count {
		g.asteroids = append(g.asteroids, SpawnLargeAsteroid())
	}
	g.state = StatePlaying
}

func (g *Game) goLevelClear() {
	g.state = StateLevelClear
	g.pauseTick = levelClearPauseTicks
	g.bullets = nil
	g.ship.Reset()
}

func (g *Game) goPlayerDead() {
	g.state = StatePlayerDead
	g.pauseTick = deadPauseTicks
	if g.lives <= 1 {
		g.particles.Explode(g.ship.Pos, 200, 80, 2.0) // bigger, longer when game over
	} else {
		g.particles.Explode(g.ship.Pos, 100, 100, 0.75)
	}
	g.ship.Alive = false
}

func (g *Game) goGameOver() {
	g.state = StateGameOver
}

// ---------- per-state updates ------------------------------------------------

func (g *Game) updateTitle() {
	for _, a := range g.asteroids {
		a.Update()
	}
	if isJustPressed(ebiten.KeyEnter) {
		g.startGame()
	}
}

func (g *Game) updatePlaying() {
	// Ship movement and optional bullet spawn.
	if newBullet := g.ship.Update(); newBullet != nil && g.fireCooldown == 0 {
		g.bullets = append(g.bullets, newBullet)
		g.fireCooldown = ShipFireCooldown
	}
	if g.fireCooldown > 0 {
		g.fireCooldown--
	}

	// Bullets.
	var liveBullets []*Bullet
	for _, b := range g.bullets {
		if b.Update() {
			liveBullets = append(liveBullets, b)
		}
	}
	g.bullets = liveBullets

	// Asteroids.
	for _, a := range g.asteroids {
		a.Update()
	}

	// Particles.
	g.particles.Update()

	// Collision detection.
	g.checkBulletAsteroidCollisions()
	if g.ship.IsVulnerable() {
		g.checkShipAsteroidCollision()
	}

	// Level complete when all asteroids are gone.
	if len(g.asteroids) == 0 && g.particles.Count() == 0 {
		g.level++
		g.goLevelClear()
	}
}

func (g *Game) updatePlayerDead() {
	g.particles.Update()
	// Keep remaining asteroids moving during the pause.
	for _, a := range g.asteroids {
		a.Update()
	}

	g.pauseTick--
	if g.pauseTick > 0 {
		return
	}

	g.lives--
	if g.lives <= 0 {
		g.goGameOver()
		return
	}
	g.ship.Respawn()
	g.state = StatePlaying
}

func (g *Game) updateLevelClear() {
	g.particles.Update()
	g.pauseTick--
	if g.pauseTick <= 0 {
		g.startLevel()
	}
}

func (g *Game) updateGameOver() {
	g.particles.Update()
	if isJustPressed(ebiten.KeyEnter) {
		g.startGame()
	}
	if isJustPressed(ebiten.KeyEscape) {
		g.goToTitle()
	}
}

// ---------- collision detection ----------------------------------------------

func (g *Game) checkBulletAsteroidCollisions() {
	var remainingAsteroids []*Asteroid

	for _, a := range g.asteroids {
		hit := false
		var remainingBullets []*Bullet

		for _, b := range g.bullets {
			if circles(b.Pos, 4, a.Pos, a.Radius) {
				hit = true
				g.particles.Explode(a.Pos, particleCount(a.Size), 200, a.explosionTTL())
				g.addScore(a.Score())
			} else {
				remainingBullets = append(remainingBullets, b)
			}
		}
		g.bullets = remainingBullets

		if hit {
			remainingAsteroids = append(remainingAsteroids, a.Split()...)
		} else {
			remainingAsteroids = append(remainingAsteroids, a)
		}
	}

	g.asteroids = remainingAsteroids
}

func (g *Game) checkShipAsteroidCollision() {
	for _, a := range g.asteroids {
		if circles(g.ship.Pos, g.ship.Radius, a.Pos, a.Radius) {
			g.goPlayerDead()
			return
		}
	}
}

// ---------- score helpers ----------------------------------------------------

func (g *Game) addScore(pts int) {
	g.score += pts
	for g.score >= g.nextExtraLife {
		g.lives++
		g.nextExtraLife += ExtraLifeInterval
	}
}

// ---------- draw helpers -----------------------------------------------------

func (g *Game) drawTitle(screen *ebiten.Image) {
	// Draw a handful of drifting asteroids for atmosphere.
	for _, a := range g.asteroids {
		a.Draw(screen, g.assets)
	}
	DrawTitleScreen(screen, g.assets)
}

func (g *Game) drawPlaying(screen *ebiten.Image) {
	for _, a := range g.asteroids {
		a.Draw(screen, g.assets)
	}
	for _, b := range g.bullets {
		b.Draw(screen, g.assets)
	}
	g.ship.Draw(screen, g.assets)
	g.particles.Draw(screen, g.assets.Debris)
	DrawHUD(screen, g.assets, g.score, g.level, g.lives)
}

func (g *Game) drawGameOver(screen *ebiten.Image) {
	g.particles.Draw(screen, g.assets.Debris)
	DrawGameOver(screen, g.assets, g.score)
}

func particleCount(size AsteroidSize) int {
	switch size {
	case AsteroidLarge:
		return 20
	case AsteroidMedium:
		return 12
	default:
		return 7
	}
}
