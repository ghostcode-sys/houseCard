package playground

import "cardgame/card"

type WritePlaygroundInterface interface {
	AddCards([]card.CardInterface)
	CreateHouse([]card.CardInterface) error
	StackHouse(cards []card.CardInterface) error
}

type ReadPlaygroundInterface interface {
	GetCards() []card.CardInterface
	CanCreateNewHouse([]card.CardInterface) bool
	GetHouse() []HouseInterface
}

type PlaygroundInterface interface {
	WritePlaygroundInterface
	ReadPlaygroundInterface
}

type HouseInterface interface {
	CanChange([]card.CardInterface) bool
	GetCards() []card.CardInterface
	CurrentValue() int
	IsParmanent() bool
}
