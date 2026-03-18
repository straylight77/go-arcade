package main

import (
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
)

// Asteroid is a tumbling space rock.
type Asteroid struct {
	Pos          Vec2
	Vel          Vec2
	Angle        float64 // current rotation angle (visual only)
	RotateSpeed  float64 // radians per tick
	Size         AsteroidSize
	Radius       float64
}

// NewAsteroid creates an asteroid of the given size at pos with a random
// velocity pointing in a general direction determined by baseAngle.
func NewAsteroid(pos Vec2, size AsteroidSize, baseAngle float64) *Asteroid {
	speed := asteroidSpeed(size)

	// Spread the velocity within ±40° of baseAngle so split fragments fan out.
	spread := (rand.Float64() - 0.5) * (math.Pi / 2.25)
	angle := baseAngle + spread

	return &Asteroid{
		Pos:         pos,
		Vel:         Vec2{math.Cos(angle) * speed, math.Sin(angle) * speed},
		Angle:       rand.Float64() * math.Pi * 2,
		RotateSpeed: (rand.Float64()*0.04 + 0.01) * randomSign(),
		Size:        size,
		Radius:      radiusForSize(size),
	}
}

// SpawnLargeAsteroid creates a large asteroid on a random screen edge,
// aimed roughly toward the play area. Used when spawning a new level.
func SpawnLargeAsteroid() *Asteroid {
	var pos Vec2
	var angle float64

	switch rand.Intn(4) {
	case 0: // top edge
		pos = Vec2{rand.Float64() * ScreenWidth, 0}
		angle = rand.Float64()*math.Pi/2 + math.Pi/4 // downward
	case 1: // bottom edge
		pos = Vec2{rand.Float64() * ScreenWidth, ScreenHeight}
		angle = -rand.Float64()*math.Pi/2 - math.Pi/4 // upward
	case 2: // left edge
		pos = Vec2{0, rand.Float64() * ScreenHeight}
		angle = (rand.Float64() - 0.5) * math.Pi / 2 // rightward
	default: // right edge
		pos = Vec2{ScreenWidth, rand.Float64() * ScreenHeight}
		angle = math.Pi + (rand.Float64()-0.5)*math.Pi/2 // leftward
	}

	return NewAsteroid(pos, AsteroidLarge, angle)
}

// Update advances physics.
func (a *Asteroid) Update() {
	a.Pos.X = wrap(a.Pos.X+a.Vel.X, ScreenWidth)
	a.Pos.Y = wrap(a.Pos.Y+a.Vel.Y, ScreenHeight)
	a.Angle += a.RotateSpeed
}

// Draw renders the asteroid sprite centred on its position.
func (a *Asteroid) Draw(screen *ebiten.Image, assets *Assets) {
	sprite := a.sprite(assets)
	w, h := sprite.Bounds().Dx(), sprite.Bounds().Dy()

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(-float64(w)/2, -float64(h)/2)
	op.GeoM.Rotate(a.Angle)
	op.GeoM.Translate(a.Pos.X, a.Pos.Y)
	screen.DrawImage(sprite, op)
}

// Score returns the point value for destroying this asteroid.
func (a *Asteroid) Score() int {
	switch a.Size {
	case AsteroidLarge:
		return ScoreLarge
	case AsteroidMedium:
		return ScoreMedium
	default:
		return ScoreSmall
	}
}

// Split returns the two smaller asteroids produced when this one is destroyed.
// Returns nil when already at the smallest size.
func (a *Asteroid) Split() []*Asteroid {
	var nextSize AsteroidSize
	switch a.Size {
	case AsteroidLarge:
		nextSize = AsteroidMedium
	case AsteroidMedium:
		nextSize = AsteroidSmall
	default:
		return nil
	}

	// The two fragments fly off in roughly opposite directions.
	baseAngle := math.Atan2(a.Vel.Y, a.Vel.X)
	return []*Asteroid{
		NewAsteroid(a.Pos, nextSize, baseAngle+math.Pi/4),
		NewAsteroid(a.Pos, nextSize, baseAngle-math.Pi/4),
	}
}

// --- helpers -----------------------------------------------------------------

func (a *Asteroid) sprite(assets *Assets) *ebiten.Image {
	switch a.Size {
	case AsteroidLarge:
		return assets.AsteroidLarge
	case AsteroidMedium:
		return assets.AsteroidMed
	default:
		return assets.AsteroidSmall
	}
}

func radiusForSize(s AsteroidSize) float64 {
	switch s {
	case AsteroidLarge:
		return AsteroidRadiusLarge
	case AsteroidMedium:
		return AsteroidRadiusMedium
	default:
		return AsteroidRadiusSmall
	}
}

func asteroidSpeed(s AsteroidSize) float64 {
	switch s {
	case AsteroidLarge:
		return rand.Float64()*1.0 + 0.8
	case AsteroidMedium:
		return rand.Float64()*1.5 + 1.2
	default:
		return rand.Float64()*2.0 + 1.8
	}
}

func randomSign() float64 {
	if rand.Intn(2) == 0 {
		return 1
	}
	return -1
}
