package playground

import (
	"cardgame/card"
	"errors"
)

const (
	newHouseCreateErr = "can't create a new house"
	stackHouseErr     = "Value does not match to any house"
)

type playground struct {
	uid    string
	houses []*house
	cards  []card.CardInterface
}

func (p *playground) String() string {
	return "Playground Starting!!!"
}

func (p *playground) getCardsRankSum(cards []card.CardInterface) int {
	cardRankSum := 0
	for _, card := range cards {
		cardRankSum += card.GetRank()
	}
	return cardRankSum
}

func (p *playground) AddCards(cards []card.CardInterface) {
	p.cards = append(p.cards, cards...)
}

func (p *playground) GetCards() []card.CardInterface {
	return p.cards
}

func (p *playground) CanCreateNewHouse(cards []card.CardInterface) bool {
	if len(p.houses) == 2 {
		return false
	}
	if len(p.houses) == 1 {
		countRank := p.getCardsRankSum(cards)
		if countRank < 9 || countRank > 13 {
			return false
		}
		if p.houses[0].value == countRank {
			return false
		}
	}
	return true
}

func (p *playground) CreateHouse(cards []card.CardInterface) error {
	if !p.CanCreateNewHouse(cards) {
		return errors.New(newHouseCreateErr)
	}
	newHouse := house{}
	newHouse.StackHouse(cards)
	p.houses = append(p.houses, &newHouse)
	return nil
}

func (p *playground) StackHouse(cards []card.CardInterface) error {
	cardValues := p.getCardsRankSum(cards)

	for _, house := range p.houses {
		if house.value == cardValues {
			house.StackHouse(cards)
			return nil
		}
	}
	return errors.New(stackHouseErr)
}

func (p *playground) GetHouse() []HouseInterface {
	readHouses := make([]HouseInterface, len(p.houses))

	for i, h := range p.houses {
		readHouses[i] = h
	}
	return readHouses
}
