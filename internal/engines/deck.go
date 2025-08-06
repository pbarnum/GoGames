package engines

import (
	"iter"
	"math/rand"

	"gogames/internal/universal"
)

const defaultDeckSize = 52
const suitMax = 13

type Deck struct {
	cards            []Card
	maxCards         int
	deckCount        int
	isTopCardExposed bool
	cardsFinalized   bool
}

func NewDeck(options ...DeckOption) *Deck {
	deck := Deck{
		cards:     make([]Card, defaultDeckSize),
		deckCount: 1,
		maxCards:  defaultDeckSize,
	}
	universal.ApplyOptions(&deck, options...)

	if !deck.cardsFinalized {
		for i := range len(deck.cards) {
			deck.cards[i] = Card{rank: (i % suitMax) + 1, suit: Suit(i % 4)}
		}
	}

	return &deck
}

func (d Deck) CardsRemaining() int {
	return len(d.cards)
}

func (d Deck) IsEmpty() bool {
	return d.CardsRemaining() > 0
}

func (d Deck) Range() iter.Seq[Card] {
	return func(yield func(Card) bool) {
		for _, card := range d.cards {
			if !yield(card) {
				return
			}
		}
	}
}

func (d Deck) At(index int) (Card, bool) {
	if index < 0 || index >= d.CardsRemaining() {
		return Card{}, false
	}

	return d.cards[index], true
}

func (d Deck) TopCard() (Card, bool) {
	return d.At(d.CardsRemaining() - 1)
}

func (d *Deck) PopCard() (Card, bool) {
	if d.CardsRemaining() == 0 {
		return Card{}, false
	}

	card, ok := d.TopCard()
	if !ok {
		return Card{}, false
	}

	d.cards = d.cards[:d.CardsRemaining()-1]
	return card, true
}

func (d *Deck) PushCard(card Card) bool {
	if d.CardsRemaining() < d.maxCards {
		d.cards = append(d.cards, card)
		return true
	}

	return false
}

func (d Deck) Shuffle() {
	rand.Shuffle(len(d.cards), func(i, j int) {
		d.cards[i], d.cards[j] = d.cards[j], d.cards[i]
	})
}

type DeckOption = universal.Option[*Deck]

func DeckCount(c int) DeckOption {
	return func(d *Deck) {
		if c > 0 {
			max := c * defaultDeckSize
			d.deckCount = c
			d.maxCards = max
			d.cards = make([]Card, max)
		}
	}
}

// PresetCards overrides the deck count
func PresetCards(cards []Card) DeckOption {
	return func(d *Deck) {
		d.cards = cards
		d.cardsFinalized = true
	}
}

func ExposeTopCard() DeckOption {
	return func(d *Deck) {
		d.isTopCardExposed = true
	}
}
