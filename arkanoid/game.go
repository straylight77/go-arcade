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
	Paddle Paddle
}

func NewGame() *Game {
	g := &Game{
		Paddle: *NewPaddle(),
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
	g.Paddle.Update()
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.Black)
	g.Paddle.Draw(screen)
}
