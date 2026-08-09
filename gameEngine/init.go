package gameengine

import (
	"cardgame/card"
	"cardgame/playground"

	"github.com/google/uuid"
)

func CreateEngine() EngineInterface {
	uid := uuid.NewString()
	deck := card.CreateDeck()
	playground := playground.CreatePlayGround()
	return &engine{
		uid:        uid,
		deck:       deck,
		playground: playground,
		state:      Start,
	}
}
