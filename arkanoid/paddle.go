package main

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	PaddleWidth  = 100
	PaddleHeight = 16
	PaddleSpeed  = 6.0
	PaddleY      = 560
)

type Paddle struct {
	X     float32
	Width float32
}

func NewPaddle() *Paddle {
	return &Paddle{
		X:     (ScreenWidth - PaddleWidth) / 2,
		Width: PaddleWidth,
	}
}

func (p *Paddle) Update() {
	if ebiten.IsKeyPressed(ebiten.KeyLeft) || ebiten.IsKeyPressed(ebiten.KeyA) {
		p.X -= PaddleSpeed
	}
	if ebiten.IsKeyPressed(ebiten.KeyRight) || ebiten.IsKeyPressed(ebiten.KeyD) {
		p.X += PaddleSpeed
	}

	// clamp keeps the paddle fully on screen.
	if p.X < 0 {
		p.X = 0
	}
	if max := ScreenWidth - p.Width; p.X > max {
		p.X = max
	}
}

func (p *Paddle) Draw(screen *ebiten.Image) {
	const thickness = 2 // px

	x, y, w, h := float32(p.X), float32(PaddleY), float32(p.Width), float32(PaddleHeight)

	vector.FillRect(screen, x, y, w, h,
		color.RGBA{R: 60, G: 60, B: 80, A: 255}, false)

	vector.StrokeRect(screen, x, y, w, h,
		thickness, color.RGBA{R: 120, G: 220, B: 255, A: 255}, false)
}
