package card

type CardInterface interface {
	String() string
	SetValue(int)
	GetValue() int
	GetRank() int
	GetSuit() int
	GetSuitString() rune
}
