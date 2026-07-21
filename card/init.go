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
	// Create a local random generator seeded with the current time
	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	n := len(deck)
	for i := n - 1; i > 0; i-- {
		// Pick a random index from 0 to i
		j := r.Intn(i + 1)

		// Swap the elements
		deck[i], deck[j] = deck[j], deck[i]
	}
}
