package main

import (
	"bytes"
	_ "embed"
	"image"
	"image/color"
	_ "image/jpeg"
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
	Bullet        *ebiten.Image // bullet1 — player shots
	Debris        *ebiten.Image // bullet2 — explosion debris particles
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
		ShipOn:        mustLoadKeyed(shipOnData),
		ShipOff:       mustLoadKeyed(shipOffData),
		Bullet:        mustLoadKeyed(bullet1Data),
		Debris:        mustLoadKeyed(bullet2Data),
		AsteroidLarge: mustLoadKeyed(asteroidLargeData),
		AsteroidMed:   mustLoadKeyed(asteroidMedData),
		AsteroidSmall: mustLoadKeyed(asteroidSmallData),
	}

	tt, err := opentype.Parse(fontData)
	if err != nil {
		log.Fatal("parse font:", err)
	}

	a.FontLarge = mustNewFace(tt, 48)
	a.FontMedium = mustNewFace(tt, 28)
	a.FontSmall = mustNewFace(tt, 18)

	return a
}

// mustLoadKeyed decodes image bytes and returns an ebiten.Image with near-black
// pixels made transparent. All pixel work happens on a stdlib image.NRGBA so
// we never call ebiten.Image.ReadPixels, which requires an active GPU context.
func mustLoadKeyed(data []byte) *ebiten.Image {
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		log.Fatal("decode image:", err)
	}

	bounds := src.Bounds()
	dst := image.NewNRGBA(bounds)

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r, g, b, _ := src.At(x, y).RGBA()
			// RGBA() returns values in [0, 65535]; scale to [0, 255].
			r8, g8, b8 := uint8(r>>8), uint8(g>>8), uint8(b>>8)
			lum := (uint16(r8) + uint16(g8) + uint16(b8)) / 3
			if lum < 30 {
				dst.SetNRGBA(x, y, color.NRGBA{}) // fully transparent
			} else {
				dst.SetNRGBA(x, y, color.NRGBA{R: r8, G: g8, B: b8, A: 255})
			}
		}
	}

	return ebiten.NewImageFromImage(dst)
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
