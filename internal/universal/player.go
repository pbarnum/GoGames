package universal

import (
	"encoding/json"
	"math/rand"
	"strings"
)

type Player struct {
	id           string
	Name         string                     `json:"name"`
	Scores       map[string][]Score         `json:"scores"`
	GamesWon     int                        `json:"games_won"`
	GamesLost    int                        `json:"games_lost"`
	StatResets   int                        `json:"stat_resets"`
	Difficulties map[string]string          `json:"difficulties"`
	GameOptions  map[string]json.RawMessage `json:"game_options"`
}

func (p *Player) ID() string {
	if p.id == "" {
		p.id = newID()
	}

	return p.id
}

func (p *Player) MarshalJSON() ([]byte, error) {
	alias := struct {
		Player
		ID string `json:"id"`
	}{
		Player: *p,
		ID:     p.ID(),
	}

	return json.Marshal(alias)
}

func (p *Player) UnmarshalJSON(data []byte) error {
	type Aplayer Player
	var alias struct {
		Aplayer
		ID string `json:"id"`
	}

	if err := json.Unmarshal(data, &alias); err != nil {
		return err
	}

	player := Player(alias.Aplayer)
	player.id = alias.ID
	p = &player

	return nil
}

func newID() string {
	const characters = "abcdefghijklmnopqrstuvwxyz0123456789"
	var builder strings.Builder

	for range 16 {
		builder.WriteByte(characters[rand.Intn(len(characters))])
	}

	return builder.String()
}

// func (p Player) GetAllStats() map[string]any {
// 	return map[string]any{
// 		"name":       p.Name,
// 		"score":      p.Score,
// 		"time":       p.Time,
// 		"gamesWon":   p.GamesWon,
// 		"gamesLost":  p.GamesLost,
// 		"statResets": p.StatResets,
// 		"difficulty": p.Difficulty,
// 		"options":    p.Options,
// 	}
// }
