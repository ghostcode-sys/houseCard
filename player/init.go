package player

import "github.com/google/uuid"

func CreatePlayer(playerName string) PlayerInterface {
	var candidate PlayerInterface
	candidate = &player{
		name:   playerName,
		uid:    uuid.NewString(),
		status: Inactive,
	}
	return candidate
}
