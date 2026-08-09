package card

import "fmt"

type SuitEnum int

const (
	Club SuitEnum = iota
	Diamond
	Heart
	Spade
)

type card struct {
	rank  int
	suit  SuitEnum
	value int
}

func (c *card) getRank() string {
	cardRank := ""
	switch c.rank {
	case 1:
		cardRank = "Ace"
	case 11:
		cardRank = "Joker"
	case 12:
		cardRank = "Queen"
	case 13:
		cardRank = "King"
	default:
		cardRank = fmt.Sprintf("%d", c.rank)
	}
	return cardRank
}

func (c *card) getSuit() rune {
	var cardSuit rune
	switch c.suit {
	case Club:
		cardSuit = '\u2663'
	case Diamond:
		cardSuit = '\u2666'
	case Spade:
		cardSuit = '\u2660'
	case Heart:
		cardSuit = '\u2665'
	}
	return cardSuit
}

func (c *card) String() string {
	cardRank := c.getRank()
	// for suit name
	cardSuit := c.getSuit()

	return fmt.Sprintf("%s of %c \n", cardRank, cardSuit)
}

func (c *card) SetValue(val int) {
	c.value = val
}

func (c *card) GetValue() int {
	return c.value
}

func (c *card) GetRank() int {
	return c.rank
}

func (c *card) GetSuitString() rune {
	return c.getSuit()
}

func (c *card) GetSuit() int {
	return int(c.suit)
}
