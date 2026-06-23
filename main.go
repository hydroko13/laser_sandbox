package main

import (
	"errors"
	"fmt"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
)

func main() {

	fmt.Println("Laser sandbox v0.1")

	ebiten.SetFullscreen(true)

	game := Game{}


	gameErr := ebiten.RunGame(&game)

	if gameErr != nil && !errors.Is(gameErr, gameExitErr) {
		log.Fatal(gameErr)
	}



}



