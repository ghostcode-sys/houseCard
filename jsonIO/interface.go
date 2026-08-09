package jsonio

type CardJSON struct {
	Rank int `json:"rank"`
	Suit int `json:"suit"`
}

type HouseJSON struct {
	Value     int  `json:"value"`
	Permanent bool `json:"permanent"`
}

type GameStateJSON struct {
	PlayerName      string      `json:"playerName"`
	ActiveCards     []CardJSON  `json:"activeCards"`
	PlaygroundCards []CardJSON  `json:"playgroundCards"`
	Houses          []HouseJSON `json:"houses"`
	AvailableMoves  []int       `json:"availableMoves"`
}

type ActionJSON struct {
	Action          int        `json:"action"`
	Card            CardJSON   `json:"card"`
	PlaygroundCards []CardJSON `json:"playgroundCards"`
	Houses          []int      `json:"houses"`
}

type IOInterface interface {
	DisplayState(GameStateJSON) error
	ReadAction() (ActionJSON, error)
}
