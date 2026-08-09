package player

import "cardgame/card"

func (p *player) AddValue(val int) {
	p.value += val
}

func (p *player) AddActiveCards(cards []card.CardInterface) {
	p.activeCards = append(p.activeCards, cards...)
}

func (p *player) AddPocketCards(cards []card.CardInterface) {
	for _, card := range cards {
		p.pocketCards = append(p.pocketCards, card)
		p.AddValue(card.GetValue())
	}
}

func (p *player) GetStatus() StatusEnum {
	return p.status
}

func (p *player) UpdateStatus() {
	if p.status == Active {
		p.status = Inactive
	} else {
		p.status = Active
	}
}

func (p *player) CardsToplay() []card.CardInterface {
	return p.activeCards
}

func (p *player) TotalValue() int {
	return p.value
}

func (p *player) RemoveCards(pickedCard card.CardInterface) {
	remainingCard := make([]card.CardInterface, 0)
	for _, activeCard := range p.activeCards {
		if activeCard == pickedCard {
			continue
		}
		remainingCard = append(remainingCard, activeCard)
	}
	p.activeCards = remainingCard
}

func (p *player) ChooseCard(rank int, suit int) {
	for _, c := range p.activeCards {
		if c.GetRank() == rank && c.GetSuit() == suit {
			p.currentPickedCard = c
			return
		}
	}
	p.currentPickedCard = nil
}

func (p *player) GetCurrentChooseCard() card.CardInterface {
	return p.currentPickedCard
}

func (p *player) GetActiveCard() []int {
	mp := make(map[int]bool)
	higherVal := make([]int, 0)
	for _, card := range p.activeCards {
		_, ok := mp[card.GetRank()]
		if card.GetRank() >= 9 && !ok {
			higherVal = append(higherVal, card.GetRank())
			mp[card.GetRank()] = true
		}
	}
	return higherVal
}

func (p *player) GetplayerAction() int {
	return p.action
}
