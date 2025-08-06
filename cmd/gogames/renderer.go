package main

import (
	"fmt"
	"strings"

	"gogames/games/acesup"
	"gogames/internal/engines"
	"gogames/internal/universal"
)

type CLIPrinter struct {
	log       *universal.Log
	cardWidth int
}

func NewCLIRenderer(log *universal.Log) *CLIPrinter {
	return &CLIPrinter{
		log:       log,
		cardWidth: 5,
	}
}

func (p CLIPrinter) RenderCard(c engines.Card) string {
	var v string
	switch c.Rank() {
	case 1:
		v = "A"
	case 11:
		v = "J"
	case 12:
		v = "Q"
	case 13:
		v = "K"
	default:
		v = fmt.Sprintf("%02d", c.Rank())
	}

	return fmt.Sprintf("%s%s", c.Suit().String(), v)
}

func (p CLIPrinter) RenderDeck(d *acesup.Deck) string {
	totalLines := (d.CardsRemaining() * 4) - (d.CardsRemaining() - 1) + 1
	lines := make([]string, 0, totalLines)

	for card := range d.Range() {
		if len(lines) > 0 {
			lines = lines[:len(lines)-1]
		}

		lines = append(lines, fmt.Sprintf("+%s+", strings.Repeat("-", p.cardWidth)))
		lines = append(lines, fmt.Sprintf("|%s%s|", p.RenderCard(card), strings.Repeat("-", p.cardWidth-len(p.RenderCard(card)))))
		lines = append(lines, fmt.Sprintf("|%s|", strings.Repeat(" ", p.cardWidth)))
		lines = append(lines, fmt.Sprintf("|%s%s|", strings.Repeat("-", p.cardWidth-len(p.RenderCard(card))), p.RenderCard(card)))
	}
	lines = append(lines, fmt.Sprintf("+%s+", strings.Repeat("-", p.cardWidth)))

	return strings.Join(lines, "\n")
}
