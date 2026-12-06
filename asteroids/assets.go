package main

import (
	"bytes"
	_ "embed"
	"image"
	_ "image/png"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
)

// Embed all assets into the binary so the game is self-contained.
//
//go:embed assets/small_ship_on.png
var shipOnData []byte

//go:embed assets/small_ship_off.png
var shipOffData []byte

//go:embed assets/bullet1.png
var bullet1Data []byte

//go:embed assets/bullet2.png
var bullet2Data []byte

//go:embed assets/asteroid1_large.png
var asteroidLargeData []byte

//go:embed assets/asteroid1_med.png
var asteroidMedData []byte

//go:embed assets/asteroid1_small.png
var asteroidSmallData []byte

//go:embed assets/HyperspaceBold.ttf
var fontData []byte

// Assets holds every loaded game asset.
type Assets struct {
	ShipOn        *ebiten.Image
	ShipOff       *ebiten.Image
	Bullet        *ebiten.Image // bullet2 — player shots
	Debris        *ebiten.Image // bullet1 — explosion debris particles
	AsteroidLarge *ebiten.Image
	AsteroidMed   *ebiten.Image
	AsteroidSmall *ebiten.Image

	FontLarge  font.Face
	FontMedium font.Face
	FontSmall  font.Face
}

// LoadAssets decodes every embedded asset once at startup.
// All sprites have a solid black background (JPEG-originated, no real alpha),
// so we key out near-black pixels before uploading to the GPU.
func LoadAssets() *Assets {
	a := &Assets{
		ShipOn:        mustLoadImage(shipOnData),
		ShipOff:       mustLoadImage(shipOffData),
		Bullet:        mustLoadImage(bullet2Data),
		Debris:        mustLoadImage(bullet1Data),
		AsteroidLarge: mustLoadImage(asteroidLargeData),
		AsteroidMed:   mustLoadImage(asteroidMedData),
		AsteroidSmall: mustLoadImage(asteroidSmallData),
	}

	tt, err := opentype.Parse(fontData)
	if err != nil {
		log.Fatal("parse font:", err)
	}

	a.FontLarge = mustNewFace(tt, 108)
	a.FontMedium = mustNewFace(tt, 28)
	a.FontSmall = mustNewFace(tt, 18)

	return a
}

func mustLoadImage(data []byte) *ebiten.Image {
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		log.Fatal("decode image:", err)
	}
	return ebiten.NewImageFromImage(src)
}

func mustNewFace(tt *opentype.Font, size float64) font.Face {
	face, err := opentype.NewFace(tt, &opentype.FaceOptions{
		Size:    size,
		DPI:     72,
		Hinting: font.HintingFull,
	})
	if err != nil {
		log.Fatal("new font face:", err)
	}
	return face
}
