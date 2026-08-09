package player

import (
	"errors"
	"io"
	"slices"

	"cardgame/card"
	jsonio "cardgame/jsonIO"
	"cardgame/playground"
)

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

func (p *player) GetplayerAction(moves []Move, pgCards []card.CardInterface, houses []playground.HouseInterface) (Move, card.CardInterface, []card.CardInterface, playground.HouseInterface, error) {
	for {
		state := jsonio.GameStateJSON{
			PlayerName:      p.name,
			ActiveCards:     cardsToJSON(p.activeCards),
			PlaygroundCards: cardsToJSON(pgCards),
			Houses:          housesToJSON(houses),
			AvailableMoves:  movesToJSON(moves),
		}
		if err := p.io.DisplayState(state); err != nil {
			return 0, nil, nil, nil, err
		}

		resp, err := p.io.ReadAction()
		if err != nil {
			if errors.Is(err, io.EOF) {
				return 0, nil, nil, nil, err
			}
			continue
		}

		action := Move(resp.Action)
		if !slices.Contains(moves, action) {
			continue
		}

		p.ChooseCard(resp.Card.Rank, resp.Card.Suit)
		chosenCard := p.GetCurrentChooseCard()
		if chosenCard == nil {
			continue
		}

		pickedCards, ok := matchPlaygroundCards(resp.PlaygroundCards, pgCards)
		if !ok {
			continue
		}

		pickedHouses, ok := matchHouses(resp.Houses[0], houses)
		if !ok {
			continue
		}

		return action, chosenCard, pickedCards, pickedHouses, nil
	}
}

func cardsToJSON(cards []card.CardInterface) []jsonio.CardJSON {
	out := make([]jsonio.CardJSON, 0, len(cards))
	for _, c := range cards {
		out = append(out, jsonio.CardJSON{Rank: c.GetRank(), Suit: c.GetSuit()})
	}
	return out
}

func housesToJSON(houses []playground.HouseInterface) []jsonio.HouseJSON {
	out := make([]jsonio.HouseJSON, 0, len(houses))
	for _, h := range houses {
		out = append(out, jsonio.HouseJSON{Value: h.CurrentValue(), Permanent: h.IsParmanent()})
	}
	return out
}

func movesToJSON(moves []Move) []int {
	out := make([]int, 0, len(moves))
	for _, m := range moves {
		out = append(out, int(m))
	}
	return out
}

func matchPlaygroundCards(want []jsonio.CardJSON, available []card.CardInterface) ([]card.CardInterface, bool) {
	matched := make([]card.CardInterface, 0, len(want))
	used := make([]bool, len(available))
	for _, w := range want {
		found := false
		for i, c := range available {
			if used[i] || c.GetRank() != w.Rank || c.GetSuit() != w.Suit {
				continue
			}
			matched = append(matched, c)
			used[i] = true
			found = true
			break
		}
		if !found {
			return nil, false
		}
	}
	return matched, true
}

func matchHouses(want int, available []playground.HouseInterface) (playground.HouseInterface, bool) {
	var matched playground.HouseInterface
	for _, house := range available {
		if want == house.CurrentValue() {
			return house, false
		}
	}
	return matched, false
}
