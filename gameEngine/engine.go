package gameengine

import (
	"cardgame/card"
	"cardgame/player"
	"cardgame/playground"
	"sync"
)

type GameState int

type Move uint16

const (
	MoveThrow Move = iota
	MoveCreateHouse
	MoveStackHouse
	MoveUpdateHouse
	MovePickCard
	MovePickHouse
)

const (
	Start GameState = iota
	WaitingForPlayerAddition
	WaitingForPlayerAction
	End
)

type engine struct {
	uid        string
	deck       []card.CardInterface
	players    []player.PlayerInterface
	playground playground.PlaygroundInterface
	state      GameState
	// observer   observerinterface.ObserverInterface
	mutex    sync.Mutex
	waitChan chan bool
}

func (e *engine) AddPlayer(p player.PlayerInterface) {
	e.players = append(e.players, p)
}

func (e *engine) ChangeState(state GameState) {
	e.state = state
}

func (e *engine) StartGame() {
	// forever loop
	for {

	}
}


func(e *engine) DistributeCards() {
}

func (e *engine) MovePlayerCanPlay(p player.PlayerInterface) []Move {
	moves := make([]Move, 0)
	return moves
}

