package player

import "cardgame/card"

type PlayerInterface interface {
	String() string
	CardsToplay() []card.CardInterface
	TotalValue() int
	AddPocketCards([]card.CardInterface)
	AddActiveCards([]card.CardInterface)
	AddValue(int)
	UpdateStatus()
	GetStatus() StatusEnum
	RemoveCards(card.CardInterface)
	GetCurrentChooseCard() card.CardInterface
	ChooseCard(int, int)
	GetActiveCard() []int
	GetplayerAction() int
}
