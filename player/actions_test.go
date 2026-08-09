package player

import (
	"fmt"
	"io"
	"strings"
	"testing"

	"cardgame/card"
	jsonio "cardgame/jsonIO"
)

func TestGetplayerActionValidMove(t *testing.T) {
	deck := card.CreateDeck()
	target := deck[0]
	in := fmt.Sprintf(`{"action":0,"card":{"rank":%d,"suit":%d}}`, target.GetRank(), target.GetSuit())

	p := CreatePlayer("tester", jsonio.CreateJSONIO(strings.NewReader(in), io.Discard))
	p.AddActiveCards(deck[:4])

	action, chosenCard, pickedCards, _, err := p.GetplayerAction([]Move{MoveThrow}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if action != MoveThrow {
		t.Errorf("expected MoveThrow, got %d", action)
	}
	if chosenCard != target {
		t.Errorf("expected %v, got %v", target, chosenCard)
	}
	if len(pickedCards) != 0 {
		t.Errorf("expected no picked cards or houses")
	}
}

func TestGetplayerActionRepromptsOnInvalidInput(t *testing.T) {
	deck := card.CreateDeck()
	target := deck[0]
	in := fmt.Sprintf(`{"action":4,"card":{"rank":%d,"suit":%d}}
{"action":0,"card":{"rank":99,"suit":0}}
{"action":0,"card":{"rank":%d,"suit":%d}}`,
		target.GetRank(), target.GetSuit(), target.GetRank(), target.GetSuit())

	p := CreatePlayer("tester", jsonio.CreateJSONIO(strings.NewReader(in), io.Discard))
	p.AddActiveCards(deck[:4])

	action, chosenCard, _, _, err := p.GetplayerAction([]Move{MoveThrow}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if action != MoveThrow || chosenCard != target {
		t.Errorf("expected MoveThrow with %v, got %d %v", target, action, chosenCard)
	}
}

func TestGetplayerActionEOF(t *testing.T) {
	p := CreatePlayer("tester", jsonio.CreateJSONIO(strings.NewReader(""), io.Discard))
	if _, _, _, _, err := p.GetplayerAction([]Move{MoveThrow}, nil, nil); err == nil {
		t.Error("expected error when input is exhausted")
	}
}
