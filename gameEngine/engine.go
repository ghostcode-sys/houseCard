package gameengine

import (
	"cardgame/card"
	"cardgame/player"
	"cardgame/playground"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"
)

type GameState int

const (
	Start GameState = iota
	Loading
	WaitingForPlayerAddition
	DistributeFirst4Cards
	SendPlayerAction
	DistributeFirst8Cards
	DistributeFirst12Cards
	UpdatePlayground
	End
)

type engine struct {
	uid        string
	deck       []card.CardInterface
	cardIdx    int
	players    []player.PlayerInterface
	playground playground.PlaygroundInterface
	state      GameState
	mutex      sync.Mutex
	waitChan   chan bool
}

func (e *engine) AddPlayer(p player.PlayerInterface) {
	e.players = append(e.players, p)
}

func (e *engine) ChangeState(state GameState) {
	e.state = state
}

func (e *engine) ActivePlayer() player.PlayerInterface {
	for _, p := range e.players {
		if p.GetStatus() == player.Active {
			return p
		}
	}
	return nil
}

func (e *engine) gameStateManager() GameState {

	switch e.state {
	case Start:
		fmt.Println("starting")
		e.state = Loading
	case Loading:
		fmt.Println("loading") 
		e.state = WaitingForPlayerAddition
	case WaitingForPlayerAddition:
		fmt.Println("Waiting for 2 players")
		if len(e.players) < 2 {
			e.state = WaitingForPlayerAddition
		}
		e.state = DistributeFirst4Cards
	case DistributeFirst4Cards:
		e.DistributeCards()
	case SendPlayerAction:
		if !e.requestPlayerAction() {
			e.state = End
		}
	case UpdatePlayground:

	default:
		e.state = End
	}

	return e.state
}

func (e *engine) StartGame() {
	for e.state != End {
		st := e.gameStateManager()
		fmt.Println("state: ", st)
		time.Sleep(2 * time.Second)
	}
}

func (e *engine) DistributeCards() error {
	if len(e.players) < 2 {
		return errors.New("required player are missing")
	}
	switch e.state {
	case DistributeFirst4Cards:
		e.players[0].AddActiveCards(e.deck[e.cardIdx : e.cardIdx+4])
		e.cardIdx += 4
		e.players[1].AddActiveCards(e.deck[e.cardIdx : e.cardIdx+4])
		e.cardIdx += 4
		e.playground.AddCards(e.deck[e.cardIdx : e.cardIdx+4])
		e.cardIdx += 4
	case DistributeFirst8Cards:
		e.players[0].AddActiveCards(e.deck[e.cardIdx : e.cardIdx+8])
		e.cardIdx += 8
		e.players[1].AddActiveCards(e.deck[e.cardIdx : e.cardIdx+8])
		e.cardIdx += 8
	case DistributeFirst12Cards:
		e.players[0].AddActiveCards(e.deck[e.cardIdx : e.cardIdx+12])
		e.cardIdx += 12
		e.players[1].AddActiveCards(e.deck[e.cardIdx : e.cardIdx+12])
		e.cardIdx += 12
	default:
		return errors.New("Wrong state for card Distribution")
	}

	return nil
}

func (e *engine) MovePlayerCanPlay(p player.PlayerInterface) []player.Move {
	movesCanPlay := make([]player.Move, 0)

	playGroundCards := e.playground.GetCards()
	playGroundHouses := e.playground.GetHouse()
	activePlayer := e.ActivePlayer()

	activeHigherCard := activePlayer.GetActiveCard()

	// default move
	movesCanPlay = append(movesCanPlay, player.MoveThrow)

	if e.canCreateHouse(playGroundCards, playGroundHouses, activePlayer.GetCurrentChooseCard(), activeHigherCard) {
		movesCanPlay = append(movesCanPlay, player.MoveCreateHouse)
	}

	if e.canStackHouse(playGroundCards, playGroundHouses, activePlayer.GetCurrentChooseCard(), activeHigherCard) {
		movesCanPlay = append(movesCanPlay, player.MoveStackHouse)
	}

	if e.canPickCards(playGroundCards, activePlayer.GetCurrentChooseCard()) {
		movesCanPlay = append(movesCanPlay, player.MovePickCard)
	}

	if e.canPickHouse(playGroundHouses, activePlayer.GetCurrentChooseCard()) {
		movesCanPlay = append(movesCanPlay, player.MovePickHouse)
	}

	return movesCanPlay
}

func (e *engine) requestPlayerAction() bool {
	activePlayer := e.ActivePlayer()
	if activePlayer == nil {
		return false
	}
	moves := e.MovePlayerCanPlay(activePlayer)
	_, _, _, _, err := activePlayer.GetplayerAction(moves, e.playground.GetCards(), e.playground.GetHouse())
	return err == nil
}

func (e *engine) subsets(cards []card.CardInterface) [][]card.CardInterface {
	result := make([][]card.CardInterface, 0)
	subset := make([]card.CardInterface, 0)
	var dfs func(i, sum int)

	dfs = func(i, sum int) {
		if sum > 13 {
			return
		}

		if i == len(cards) {
			result = append(result, slices.Clone(subset))
			return
		}

		subset = append(subset, cards[i])
		dfs(i+1, sum+cards[i].GetRank())

		subset = subset[:len(subset)-1]
		dfs(i+1, sum)
	}

	return result
}

func (e *engine) cardSum(cards []card.CardInterface, playerCards ...card.CardInterface) int {
	sm := 0
	for _, card := range cards {
		sm += card.GetRank()
	}
	for _, playerCard := range playerCards {
		sm += playerCard.GetRank()
	}
	return sm
}

func (e *engine) canPickHouse(houses []playground.HouseInterface, playerCard card.CardInterface) bool {
	if len(houses) == 0 {
		return false
	}
	pickHouse := false
	if len(houses) == 2 {
		for _, house := range houses {
			pickHouse = pickHouse || (house.CurrentValue() == playerCard.GetRank())
		}
	}
	return pickHouse
}

func (e *engine) canPickCards(playgroundCard []card.CardInterface, playerCard card.CardInterface) bool {
	for _, sets := range e.subsets(playgroundCard) {
		if e.cardSum(sets) == playerCard.GetRank() {
			return true
		}
	}
	return false
}

func (e *engine) GetPickedCard(playgroundCard []card.CardInterface, houses []playground.HouseInterface, playerCard card.CardInterface) ([][]card.CardInterface, playground.HouseInterface) {
	var pickedHouse playground.HouseInterface
	pickedCards := make([][]card.CardInterface, 0)
	for _, sets := range e.subsets(playgroundCard) {
		if e.cardSum(sets) == playerCard.GetRank() {
			pickedCards = append(pickedCards, sets)
		}
	}

	for _, house := range houses {
		if house.CurrentValue() == playerCard.GetRank() {
			pickedHouse = house
		}
	}
	return pickedCards, pickedHouse
}

func (e *engine) canCreateHouse(playgroundCard []card.CardInterface, houses []playground.HouseInterface, playerCard card.CardInterface, playerHigherCard []int) bool {
	countPermanentHouse := 0
	houseNum := len(houses)

	//let check the sets
	sets := e.subsets(playgroundCard)

	// check for permanent house
	for _, house := range houses {
		if house.IsParmanent() {
			countPermanentHouse++
		}

	}
	if countPermanentHouse == 2 {
		return false
	}

	switch houseNum {
	case 2:
		house1Val := houses[0]
		house2Val := houses[1]
		// check for house 1
		for _, sub := range sets {
			newHouseVal := house1Val.CurrentValue() + playerCard.GetRank() + e.cardSum(sub)
			if !house1Val.IsParmanent() && house1Val.CurrentValue()+newHouseVal <= 13 && house1Val.CurrentValue()+newHouseVal != house2Val.CurrentValue() {
				if slices.Contains(playerHigherCard, newHouseVal) {
					return true
				}
			}

			newHouseVal = house2Val.CurrentValue() + playerCard.GetRank() + e.cardSum(sub)
			if !house2Val.IsParmanent() && house2Val.CurrentValue()+newHouseVal <= 13 && house2Val.CurrentValue()+newHouseVal != house1Val.CurrentValue() {
				if slices.Contains(playerHigherCard, newHouseVal) {
					return true
				}
			}
		}

	case 1:
		house1Val := houses[0]
		for _, sub := range sets {
			newHouseVal := house1Val.CurrentValue() + playerCard.GetRank() + e.cardSum(sub)
			if !house1Val.IsParmanent() && house1Val.CurrentValue()+newHouseVal <= 13 {
				if slices.Contains(playerHigherCard, newHouseVal) {
					return true
				}
			}

			newCardVal := e.cardSum(sub, playerCard)

			if newCardVal >= 9 && newCardVal <= 13 && newCardVal != house1Val.CurrentValue() && slices.Contains(playerHigherCard, newCardVal) {
				return true
			}
		}
	default:
		for _, sub := range sets {
			newCardVal := e.cardSum(sub, playerCard)
			if newCardVal >= 9 && newCardVal <= 13 && slices.Contains(playerHigherCard, newCardVal) {
				return true
			}
		}
	}
	return false
}

func (e *engine) canStackHouse(playgroundCard []card.CardInterface, houses []playground.HouseInterface, playerCard card.CardInterface, playerHigherCard []int) bool {
	sets := e.subsets(playgroundCard)

	for _, house := range houses {
		for _, set := range sets {
			newCardVal := house.CurrentValue() + e.cardSum(set, playerCard)
			if !house.IsParmanent() && slices.Contains(playerHigherCard, newCardVal) {
				return true
			}
		}
	}
	return false
}
