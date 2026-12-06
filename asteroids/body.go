package main

import "github.com/hajimehoshi/ebiten/v2"

type Body struct {
	Pos    Vec2    // position on screen
	Vel    Vec2    // velocity vector
	Angle  float64 // facing angle in radians
	Radius float64 // size of the hitbox circle
	Alive  bool    // gets removed from game if false
}

// Tick advances the body one frame along its velocity, wrapping at the screen edges.
func (b *Body) Tick() {
	b.Pos.X = wrap(b.Pos.X+b.Vel.X, ScreenWidth)
	b.Pos.Y = wrap(b.Pos.Y+b.Vel.Y, ScreenHeight)
}

// Hits reports whether this body's hitcircle overlaps the other's.
func (b *Body) Hits(other *Body) bool {
	return circles(b.Pos, b.Radius, other.Pos, other.Radius)
}

// DrawSprite draws the sprite centred and rotated on the body, fully opaque.
func (b *Body) DrawSprite(screen *ebiten.Image, img *ebiten.Image) {
	b.drawSprite(screen, img, 1)
}

// drawSprite is DrawSprite with a caller-chosen alpha (1 = opaque, 0 = invisible).
func (b *Body) drawSprite(screen *ebiten.Image, img *ebiten.Image, alpha float32) {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	op := &ebiten.DrawImageOptions{}

	op.GeoM.Translate(-float64(w)/2, -float64(h)/2)
	op.GeoM.Rotate(b.Angle)
	op.GeoM.Translate(b.Pos.X, b.Pos.Y)
	op.ColorScale.Scale(1, 1, 1, alpha)
	op.Filter = ebiten.FilterLinear

	screen.DrawImage(img, op)
}

// circles returns true when two circles overlap.
func circles(posA Vec2, rA float64, posB Vec2, rB float64) bool {
	dx := posA.X - posB.X
	dy := posA.Y - posB.Y
	dist2 := dx*dx + dy*dy
	sum := rA + rB
	return dist2 < sum*sum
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
