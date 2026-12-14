package main

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

type GameState int

const (
	StateTitleScreen GameState = iota
	StatePlaying
	StateLevelClear // brief pause before next level
	StatePlayerDead // brief pause before respawn
	StateGameOver
)

type Game struct {
	paddle *Paddle
	ball   *Ball
	debug  bool
}

func NewGame() *Game {
	p := NewPaddle()
	g := &Game{
		paddle: p,
		ball:   NewBall(p),
	}
	return g
}

func (g *Game) Layout(_, _ int) (int, int) {
	return ScreenWidth, ScreenHeight
}

func (g *Game) Update() error {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		return ebiten.Termination
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyF1) {
		g.debug = !g.debug
	}
	g.paddle.Update()
	g.ball.Update(g.paddle)
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.Black)
	g.ball.Draw(screen, g.debug)
	g.paddle.Draw(screen, g.debug)
}
