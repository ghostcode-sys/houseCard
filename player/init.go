package player

import (
	"cardgame/card"
	jsonio "cardgame/jsonIO"

	"github.com/google/uuid"
)

func CreatePlayer(playerName string, io jsonio.IOInterface) PlayerInterface {
	var candidate PlayerInterface
	candidate = &player{
		name:        playerName,
		uid:         uuid.NewString(),
		status:      Inactive,
		value:       0,
		activeCards: make([]card.CardInterface, 0),
		pocketCards: make([]card.CardInterface, 0),
		io:          io,
	}
	return candidate
}
