package acesup

import (
	"gogames/internal/engines"
)

type Deck struct {
	engines.Deck
}

func NewDeck() *Deck {
	return &Deck{
		Deck: *engines.NewDeck(),
	}
}

func NewEmptyDeck() *Deck {
	return &Deck{
		Deck: *engines.NewDeck(engines.PresetCards(nil)),
	}
}

func (d Deck) IsHigher(other engines.Card) bool {
	if d.CardsRemaining() > 0 {
		card, ok := d.TopCard()
		return ok && card.GreaterThan(other)
	}

	return false
}
