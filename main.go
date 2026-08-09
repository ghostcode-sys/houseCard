package main

import (
	gameengine "cardgame/gameEngine"
	"fmt"
)

func main() {
	fmt.Println("lets start the game here")
	e := gameengine.CreateEngine()
	e.StartGame()
}
