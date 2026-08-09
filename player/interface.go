package player

import (
	"cardgame/card"
	"cardgame/playground"
)

type Move int

const (
	MoveThrow Move = iota
	MoveCreateHouse
	MoveStackHouse
	MovePickCard
	MovePickHouse
)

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
	GetplayerAction(moves []Move, pgCards []card.CardInterface, houses []playground.HouseInterface) (Move, card.CardInterface, []card.CardInterface, playground.HouseInterface, error)
}
