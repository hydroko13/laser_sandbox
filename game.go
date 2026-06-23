package main

import (
	"errors"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

var gameExitErr error = errors.New("Game exited")

type Game struct {

}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{231, 231, 231, 255})
	
}

func (g *Game) Update() error {

	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		return gameExitErr
	}

	return nil
}

func (g *Game) Layout(inWidth, inHeight int) (outWidth, outHeight int) {
	return 640, 360
}