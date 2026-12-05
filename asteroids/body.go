package main

import "github.com/hajimehoshi/ebiten/v2"

type Body struct {
	Pos    Vec2    // position on screen
	Vel    Vec2    // velocity vector
	Angle  float64 // facing angle in radians
	Radius float64 // size of the hitbox circle
	Alive  bool    // gets removed from game if false
}

// Use velocity to update positon and wrap at the screen edges
func (b *Body) Tick() {
	b.Pos.X = wrap(b.Pos.X+b.Vel.X, ScreenWidth)
	b.Pos.Y = wrap(b.Pos.Y+b.Vel.Y, ScreenHeight)
}

func (b *Body) Hits(other *Body) bool {
	return circles(b.Pos, b.Radius, other.Pos, other.Radius)
}

func (b *Body) DrawSprite(screen *ebiten.Image, img *ebiten.Image) {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(-float64(w)/2, -float64(h)/2)
	op.GeoM.Rotate(b.Angle)
	op.GeoM.Translate(b.Pos.X, b.Pos.Y)
	screen.DrawImage(img, op)
}
