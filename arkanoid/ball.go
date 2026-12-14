package main

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	BallRadius = 8
	BallSpeed  = 7.0 // px/frame at 60 TPS
)

type Ball struct {
	X, Y   float32
	VX, VY float32
	Caught bool
}

func NewBall(p *Paddle) *Ball {
	return &Ball{
		X:      p.X - BallRadius + p.Width/2,
		Y:      PaddleY - BallRadius - 1,
		VX:     5,
		VY:     -5,
		Caught: true,
	}
}

func (b *Ball) Update(p *Paddle) {
	// Move position based on velocity
	b.X += b.VX
	b.Y += b.VY

	// Check for collisions
	// Left wall
	if b.X < BallRadius {
		b.X = BallRadius
		b.VX = -b.VX
	}
	// Right wall
	if b.X > float32(ScreenWidth)-BallRadius {
		b.X = float32(ScreenWidth) - BallRadius
		b.VX = -b.VX
	}
	// Top wall
	if b.Y < BallRadius {
		b.Y = BallRadius
		b.VY = -b.VY
	}
	// Bottom — ball lost
	if b.Y > float32(ScreenHeight)+BallRadius {
		//todo: replace with ball lost conditions
		b.Caught = true
		b.VX = 0
		b.VY = 0
	}

	// Paddle collision (circle vs. AABB), only when moving downward
	if b.VY > 0 {
		px, py, pw, ph := p.dimensions()

		// Closest point on the paddle rect to the ball center
		closestX := b.X
		if closestX < px {
			closestX = px
		} else if closestX > px+pw {
			closestX = px + pw
		}
		closestY := b.Y
		if closestY < py {
			closestY = py
		} else if closestY > py+ph {
			closestY = py + ph
		}

		// Distance from ball center to closest point
		dx := b.X - closestX
		dy := b.Y - closestY
		if dx*dx+dy*dy <= float32(BallRadius*BallRadius) {
			// Hit: place ball on top of paddle
			b.Y = PaddleY - BallRadius

			// Bounce angle from hit position: -1 (left edge) .. +1 (right edge)
			offset := (b.X - (px + pw/2)) / (pw / 2)
			if offset > 1 {
				offset = 1
			} else if offset < -1 {
				offset = -1
			}

			b.VX = BallSpeed * offset * 0.75
			b.VY = -float32(math.Sqrt(float64(BallSpeed*BallSpeed - b.VX*b.VX)))
		}
	}
}

func (b *Ball) Draw(screen *ebiten.Image, debug bool) {
	clr := color.RGBA{R: 120, G: 120, B: 120, A: 255}
	vector.FillCircle(screen, b.X, b.Y, BallRadius, clr, true)

	if debug {
		b.drawHitbox(screen)
	}
}

func (b *Ball) drawHitbox(screen *ebiten.Image) {
	clr := color.RGBA{R: 120, G: 220, B: 255, A: 255}
	vector.StrokeCircle(screen, b.X, b.Y, BallRadius, 1, clr, true)
}
