package engines

type Suit int

const (
	Heart = iota + 1
	Diamond
	Spade
	Club
)

func (s Suit) String() string {
	switch s {
	case Heart:
		return "\u2665"
	case Diamond:
		return "\u2666"
	case Spade:
		return "\u2660"
	case Club:
		return "\u2663"
	}
	return ""
}

type Card struct {
	rank int
	suit Suit
}

func (c Card) Suit() Suit {
	return c.suit
}

func (c Card) Rank() int {
	return c.rank
}

func (c Card) EqualSuit(other Card) bool {
	return c.suit == other.suit
}

func (c Card) EqualRank(other Card) bool {
	return c.rank == other.rank
}

func (c Card) Equal(other Card) bool {
	return c.EqualSuit(other) == c.EqualRank(other)
}

func (c Card) GreaterThan(other Card) bool {
	return c.rank > other.rank
}

func (c Card) IsFace() bool {
	return c.rank > 10
}

func (c Card) IsAce() bool {
	return c.rank == 1
}

func (c Card) IsEven() bool {
	return c.rank < 11 && c.rank%2 == 0
}

func (c Card) IsOdd() bool {
	return c.rank < 11 && c.rank%2 != 0
}

func (c Card) IsRed() bool {
	return c.suit == Heart || c.suit == Diamond
}

func (c Card) IsBlack() bool {
	return !c.IsRed()
}
