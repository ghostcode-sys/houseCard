package player

import (
	"cardgame/card"

	"github.com/google/uuid"
)

func CreatePlayer(playerName string) PlayerInterface {
	var candidate PlayerInterface
	candidate = &player{
		name:        playerName,
		uid:         uuid.NewString(),
		status:      Inactive,
		value:       0,
		activeCards: make([]card.CardInterface, 0),
		pocketCards: make([]card.CardInterface, 0),
	}
	return candidate
}
