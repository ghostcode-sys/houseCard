package gameengine

import (
	"cardgame/card"
	observerinterface "cardgame/observerInterface"
	"cardgame/playground"

	"github.com/google/uuid"
)

func CreateEngine(obs observerinterface.ObserverInterface) EngineInterface {
	uid := uuid.NewString()
	deck := card.CreateDeck()
	playground := playground.CreatePlayGround()
	return &engine{
		uid:        uid,
		deck:       deck,
		playground: playground,
		state:      Start,
		observer:   obs,
	}
}
