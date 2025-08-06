package acesup

import (
	"gogames/internal/engines"
	"gogames/internal/storage"
	"gogames/internal/universal"
)

type GameOptions struct{}

type AcesUpState struct {
	PlayStacks [4]*Deck `json:"play_stacks"`
	Deck       *Deck    `json:"deck"`
	Modifier   int      `json:"modifier"`
	ModCounter int      `json:"mod_counter"`
}

const acesUpGameName = "acesup"

type Game struct {
	*engines.CardGame[AcesUpState]
	options GameOptions
}

func NewGame(storage *storage.FileHandler, player universal.Player) *Game {
	return &Game{
		CardGame: engines.NewCardGame[AcesUpState](acesUpGameName, storage, player),
	}
}

// ##
// # Sets the current game status to running
// ##
func (g *Game) StartGame() {
	g.CardGame.NewGame()
	g.initializeDeck()
	g.Deal()
	g.ResetModCounter()
	g.ResetPointModifier()
}

func (g *Game) initializeDeck() {
	deck := NewDeck()
	deck.Shuffle()

	g.History.Reset()
	g.History.Push(AcesUpState{
		Deck: deck,
		PlayStacks: [4]*Deck{
			NewEmptyDeck(),
			NewEmptyDeck(),
			NewEmptyDeck(),
			NewEmptyDeck(),
		},
	})
}

// ##
// # Returns the current facing playable Cards
// ##
func (g *Game) GetCurrentFacingCards() []engines.Card {
	history, ok := g.History.Latest()
	if !ok {
		return nil
	}

	cards := []engines.Card{}
	for _, deck := range history.PlayStacks {
		if card, ok := deck.TopCard(); ok {
			cards = append(cards, card)
		}
	}
	return cards
}

func (g *Game) EndGame() {
	g.CardGame.EndGame(g.DidPlayerWin())
}

func (g *Game) PrintCards() string {
	return ""
}

// def printCards(self):
// 	printableDecks = []
// 	for deck in self.__discardPiles:
// 		printableDecks.append(deck.getDeckPrint())

// 	output = ''
// 	found = True
// 	index = 0
// 	while found:
// 		found = False
// 		row = ''
// 		for deck in printableDecks:
// 			row += ' '
// 			try:
// 				card = deck[index]
// 			except IndexError:
// 				card = None
// 			if card is not None:
// 				found = True
// 				row += str(card)
// 			else:
// 				row += ' ' * 7
// 		index += 1
// 		output += '\n' + row
// 	return output

// ##
// # Deals four Cards from the deck
// ##
func (g *Game) Deal() []engines.Card {
	history, ok := g.History.Latest()
	if !ok {
		return nil
	}

	if history.Deck.CardsRemaining() > 0 {
		g.SaveState(history)

		for i := range history.PlayStacks {
			card, ok := history.Deck.PopCard()
			if ok {
				history.PlayStacks[i].PushCard(card)
			}
		}

		g.ResetModCounter()
		g.ResetPointModifier()
		return g.GetCurrentFacingCards()
	}

	g.EndGame()
	return nil
}

// ##
// # Removes a Card from its pile
// ##
func (g *Game) RemoveCard(index int) {
	if g.canRemoveCardFromPile(index) {
		history, _ := g.History.Latest()

		g.SaveState(history)
		g.IncrementModCounter()
		history.PlayStacks[index].PopCard()
		g.AddRemovedCardPoints()
	}
}

func (g *Game) MoveCard(index int) bool {
	history, _ := g.History.Latest()

	if index > 0 && index < len(history.PlayStacks) {
		if cardInQuestion, ok := history.PlayStacks[index].TopCard(); ok {
			for _, pile := range history.PlayStacks {
				if _, ok := pile.TopCard(); ok {
					g.SaveState(history)
					history.PlayStacks[index].PopCard()
					pile.PushCard(cardInQuestion)
					return true
				}
			}
		}
	}

	return false
}

func (g *Game) canRemoveCardFromPile(index int) bool {
	history, _ := g.History.Latest()

	if index > 0 && index < len(history.PlayStacks) {
		if cardInQuestion, ok := history.PlayStacks[index].TopCard(); ok {
			for _, pile := range history.PlayStacks {
				if pile.IsHigher(cardInQuestion) {
					return true
				}
			}
		}
	}

	return false
}

// ##
// # Adds points to the Player's score multiplied by the mod counter
// ##
func (g *Game) AddRemovedCardPoints() {
	history, _ := g.History.Latest()
	if history.ModCounter == 2 {
		g.ResetModCounter()
		history.Modifier += 1
	}
	g.Player.Scores[acesUpGameName][len(g.Player.Scores[acesUpGameName])-1].Value += (10 * g.GetModifier())
	g.Storage.SavePlayer(g.Player)
}

func (g *Game) DidPlayerWin() bool {
	history, _ := g.History.Latest()
	for _, deck := range history.PlayStacks {
		card, ok := deck.TopCard()
		if deck.CardsRemaining() != 1 || ok && card.Rank() != 1 {
			return false
		}
	}
	return true
}

// ##
// # Adds one to the mod counter
// ##
func (g *Game) IncrementModCounter() {
	history, _ := g.History.Latest()
	history.ModCounter += 1
}

// ##
// # Resets the mod counter back to default (0)
// ##
func (g *Game) ResetModCounter() {
	history, _ := g.History.Latest()
	history.ModCounter = 0
}

// ##
// # Resets the modifier back to default (1)
// ##
func (g *Game) ResetPointModifier() {
	history, _ := g.History.Latest()
	history.Modifier = 1
}

// ##
// # Increases the point modifier by 1
// ##
func (g *Game) IncreasePointModifier() {
	history, _ := g.History.Latest()
	history.Modifier += 1
}

func (g *Game) GetModifier() int {
	history, _ := g.History.Latest()
	return history.Modifier
}
