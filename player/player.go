package player

import (
	"cardgame/card"
	jsonio "cardgame/jsonIO"
	"fmt"
)

type StatusEnum int

const (
	Active StatusEnum = iota
	Inactive
)

type player struct {
	name              string
	uid               string
	activeCards       []card.CardInterface
	pocketCards       []card.CardInterface
	status            StatusEnum
	value             int
	currentPickedCard card.CardInterface
	io                jsonio.IOInterface
}

func (p *player) String() string {
	status := ""
	switch p.status {
	case Active:
		status = "Active"
	case Inactive:
		status = "Inactive"
	}

	return fmt.Sprintf(`==========================
Name: %s, Status: %s
Active Cards : %v
Pocket Cards: %v
uid: %s
==========================
`, p.name, status, p.activeCards, p.pocketCards, p.uid)
}
