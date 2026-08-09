package playground

import (
	"cardgame/card"
)

type house struct {
	cards     []card.CardInterface
	value     int
	permanent bool
}

func (h *house) CurrentValue() int {
	return h.value
}

func (h *house) makePermanent() {
	h.permanent = true
}

func (h *house) AddCards(cards []card.CardInterface) {
	for _, card := range cards {
		h.cards = append(h.cards, card)
	}
}

func (h *house) CanChange(cards []card.CardInterface) bool {
	if h.permanent == true {
		return false
	}
	if h.value == 13 {
		return false
	}
	currentRankCount := 0
	for _, card := range h.cards {
		currentRankCount += card.GetRank()
	}

	addedRankCount := 0
	for _, card := range cards {
		addedRankCount += card.GetRank()
	}
	if currentRankCount+addedRankCount > 13 {
		return false
	}

	return true
}

func (h *house) StackHouse(cards []card.CardInterface) {
	h.AddCards(cards)
	h.makePermanent()
}

func (h *house) GetCards() []card.CardInterface {
	return h.cards
}

func (h *house) IsParmanent() bool {
	return h.permanent
}
