package card

import (
	"fmt"
	"testing"
)


func TestSuffling(t *testing.T) {
	deck := CreateDeck()

	
	fmt.Println(deck)


	for i := 0; i< 4; i++{
		if deck[i].GetRank() >= 9 {
			return 
		}
	}

	t.Errorf("No rank 9 above card found")
}