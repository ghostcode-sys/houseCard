package jsonio

import (
	"bytes"
	"io"
	"strings"
	"testing"
)

func TestDisplayState(t *testing.T) {
	var out bytes.Buffer
	gameIO := CreateJSONIO(strings.NewReader(""), &out)

	err := gameIO.DisplayState(GameStateJSON{
		PlayerName:     "p1",
		ActiveCards:    []CardJSON{{Rank: 9, Suit: 0}},
		AvailableMoves: []int{0, 1},
	})
	if err != nil {
		t.Fatal(err)
	}

	for _, want := range []string{`"playerName":"p1"`, `"rank":9`, `"availableMoves":[0,1]`} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("output missing %s: %s", want, out.String())
		}
	}
}

func TestReadAction(t *testing.T) {
	in := strings.NewReader(`{"action":2,"card":{"rank":10,"suit":3},"playgroundCards":[{"rank":4,"suit":1}],"houses":[11]}`)
	gameIO := CreateJSONIO(in, io.Discard)

	action, err := gameIO.ReadAction()
	if err != nil {
		t.Fatal(err)
	}
	if action.Action != 2 || action.Card.Rank != 10 || action.Card.Suit != 3 {
		t.Errorf("unexpected action: %+v", action)
	}
	if len(action.PlaygroundCards) != 1 || action.PlaygroundCards[0].Rank != 4 || action.PlaygroundCards[0].Suit != 1 {
		t.Errorf("unexpected playground cards: %+v", action.PlaygroundCards)
	}
	if len(action.Houses) != 1 || action.Houses[0] != 11 {
		t.Errorf("unexpected houses: %+v", action.Houses)
	}
}

func TestReadActionEOF(t *testing.T) {
	gameIO := CreateJSONIO(strings.NewReader(""), io.Discard)
	if _, err := gameIO.ReadAction(); err == nil {
		t.Error("expected error on empty input")
	}
}
