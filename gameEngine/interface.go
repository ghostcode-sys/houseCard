package gameengine

import "cardgame/player"

type EngineInterface interface {
	AddPlayer(player.PlayerInterface)
	StartGame()
}
