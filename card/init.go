package card

import (
	"math/rand"
	"time"
)

// Any initialization code for card package will be placed here.

func CreateDeck() []CardInterface {
	deck := make([]CardInterface, 52)
	for i := range 13 {
		for j := range 4 {
			deck[j*13+i] = &card{
				rank: i + 1,
				suit: SuitEnum(j),
			}
		}
	}
	shuffleDeck(deck)
	return deck
}

func shuffleDeck(deck []CardInterface) {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	n := len(deck)
	for i := n - 1; i > 0; i-- {
		j := r.Intn(i + 1)
		deck[i], deck[j] = deck[j], deck[i]
	}


	// logic to make sure always have 9 or above rank in first 4 cards to reduce complexity

	for i := 0; i < 4; i++ {
		if deck[i].GetRank() >= 9 {
			return
		}
	}

	rCard := r.Intn(5) + 9
	rSuit := r.Intn(4)
	for i := n - 1; i > 0; i-- {
		if deck[i].GetRank() == rCard && deck[i].GetSuit() == rSuit {
			deck[i], deck[0] = deck[0], deck[i]
		}
	}
}
