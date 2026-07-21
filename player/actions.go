package player

import "cardgame/card"


func (p *player) AddValue(val int) {
	p.value += val
}

func (p *player) AddActiveCards(cards []card.CardInterface) {
	for _, card := range cards{
		p.activeCards = append(p.activeCards, card)
	}
}


func (p *player)AddPocketCards(cards []card.CardInterface){
	for _, card := range cards {
		p.pocketCards = append(p.pocketCards, card)
		p.AddValue(card.GetValue())
	}
}

func (p *player) GetStatus() StatusEnum {
	return p.status
}

func (p *player) CardsToplay() []card.CardInterface{
	return p.activeCards
}


func (p *player) TotalValue() int{
	return p.value
}