package main

import (
	"fmt"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text"
)

const (
	hudPadding   = 14
	lifeIconSize = 18 // half-size of the ship icon used in the HUD
)

// DrawHUD renders the score, level, and life icons onto screen.
func DrawHUD(screen *ebiten.Image, assets *Assets, score, level, lives int) {
	white := color.White

	// Score — top-left
	text.Draw(screen, fmt.Sprintf("%07d", score), assets.FontMedium, hudPadding, 36, white)

	// Level — top-centre
	lvlStr := fmt.Sprintf("LEVEL %d", level)
	bnd := text.BoundString(assets.FontMedium, lvlStr)
	cx := (ScreenWidth - bnd.Dx()) / 2
	text.Draw(screen, lvlStr, assets.FontMedium, cx, 36, white)

	// Life icons — top-right row of small ship sprites
	for i := range lives - 1 {
		drawLifeIcon(screen, assets, ScreenWidth-hudPadding-i*(lifeIconSize*2+4))
	}
}

// drawLifeIcon draws a tiny ship icon at the given x position.
func drawLifeIcon(screen *ebiten.Image, assets *Assets, x int) {
	sprite := assets.ShipOff
	w, h := sprite.Bounds().Dx(), sprite.Bounds().Dy()

	scale := float64(lifeIconSize*2) / float64(w)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(-float64(w)/2, -float64(h)/2)
	op.GeoM.Scale(scale, scale)
	op.GeoM.Rotate(-math.Pi / 2) // Point upward (-π/2)
	op.GeoM.Translate(float64(x), float64(hudPadding+lifeIconSize))
	op.Filter = ebiten.FilterLinear
	screen.DrawImage(sprite, op)
}

// DrawCentredText draws text horizontally centred at vertical position y.
func DrawCentredText(screen *ebiten.Image, assets *Assets, msg string, y int, large bool) {
	face := assets.FontMedium
	if large {
		face = assets.FontLarge
	}
	bnd := text.BoundString(face, msg)
	x := (ScreenWidth - bnd.Dx()) / 2
	text.Draw(screen, msg, face, x, y, color.White)
}

// DrawTitleScreen renders the title / start screen.
func DrawTitleScreen(screen *ebiten.Image, assets *Assets) {
	DrawCentredText(screen, assets, "ASTEROIDS", ScreenHeight/2-60, true)
	DrawCentredText(screen, assets, "PRESS ENTER TO START", ScreenHeight/2+10, false)
	DrawCentredText(screen, assets, "ARROWS / WASD: MOVE    SPACE: FIRE", ScreenHeight/2+55, false)
}

// DrawGameOver renders the game-over screen.
func DrawGameOver(screen *ebiten.Image, assets *Assets, score int) {
	DrawCentredText(screen, assets, "GAME OVER", ScreenHeight/2-60, true)
	DrawCentredText(screen, assets, fmt.Sprintf("SCORE: %07d", score), ScreenHeight/2+10, false)
	DrawCentredText(screen, assets, "PRESS ENTER TO PLAY AGAIN", ScreenHeight/2+55, false)
}

// DrawLevelClear renders the brief level-clear banner.
func DrawLevelClear(screen *ebiten.Image, assets *Assets, nextLevel int) {
	DrawCentredText(screen, assets, fmt.Sprintf("LEVEL %d", nextLevel), ScreenHeight/2-30, true)
	DrawCentredText(screen, assets, "GET READY", ScreenHeight/2+30, false)
}
