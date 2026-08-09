package main

import (
	"fmt"
	"os"

	gameengine "cardgame/gameEngine"
	jsonio "cardgame/jsonIO"
	"cardgame/player"
)

func main() {
	fmt.Println("lets start the game here")
	gameIO := jsonio.CreateJSONIO(os.Stdin, os.Stdout)
	e := gameengine.CreateEngine()
	e.AddPlayer(player.CreatePlayer("player1", gameIO))
	e.AddPlayer(player.CreatePlayer("player2", gameIO))
	e.StartGame()
}
