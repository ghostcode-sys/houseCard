package player

import "cardgame/card"

type PlayerInterface interface {
	String() string
	CardsToplay() []card.CardInterface
	TotalValue() int
	AddPocketCards([]card.CardInterface)
	AddActiveCards([]card.CardInterface)
	AddValue(int)
}
