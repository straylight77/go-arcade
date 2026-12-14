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
	p.clamp()
}

// clamp keeps the paddle fully on screen.
func (p *Paddle) clamp() {
	if p.X < 0 {
		p.X = 0
	}
	if max := ScreenWidth - p.Width; p.X > max {
		p.X = max
	}
}

func (p *Paddle) dimensions() (float32, float32, float32, float32) {
	return float32(p.X), float32(PaddleY), float32(p.Width), float32(PaddleHeight)
}

func (p *Paddle) Draw(screen *ebiten.Image, debug bool) {
	x, y, w, h := p.dimensions()
	clr := color.RGBA{R: 60, G: 60, B: 80, A: 255}
	vector.FillRect(screen, x, y, w, h, clr, false)

	if debug {
		p.drawHitbox(screen)
	}
}

func (p *Paddle) drawHitbox(screen *ebiten.Image) {
	x, y, w, h := p.dimensions()
	clr := color.RGBA{R: 120, G: 220, B: 255, A: 255}
	vector.StrokeRect(screen, x, y, w, h, 1, clr, false)
}
