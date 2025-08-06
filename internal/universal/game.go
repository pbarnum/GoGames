package universal

import "time"

type Game struct {
	ID           string                     `json:"id"`
	Name         string                     `json:"name"`
	Scores       map[string][]Score         `json:"scores"`
	GamesWon     int                        `json:"games_won"`
	GamesLost    int                        `json:"games_lost"`
	StatResets   int                        `json:"stat_resets"`
	Difficulties map[string]string          `json:"difficulties"`
	GameOptions  map[string]json.RawMessage `json:"game_options"`
}

type Score struct {
	Value     int       `json:"value"`
	CreatedAt time.Time `json:"created_at"`
}
