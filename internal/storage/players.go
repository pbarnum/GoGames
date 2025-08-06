package storage

import (
	"errors"
	"gogames/internal/universal"
)

type PlayersData struct {
	Version      semVer                      `json:"version"`
	Players      map[string]universal.Player `json:"players"`
	LastPlayerID string                      `json:"last_player_id"`
}

func (PlayersData) FileName() string {
	return "players.json"
}

type PlayerSync struct {
	*fileHandler[PlayersData]
}

func NewPlayerSync(version string) (*PlayerSync, error) {
	fh, err := NewFileHandler[PlayersData](version)
	if err != nil {
		return nil, err
	}

	return &PlayerSync{fileHandler: fh}, nil
}

// ListAllPlayers returns a slice of all player names.
func (ps *PlayerSync) ListAllPlayers() []string {
	ps.mu.Lock()
	defer ps.mu.Unlock()

	var names []string
	for _, player := range ps.fileData.Players {
		names = append(names, player.Name)
	}
	return names
}

// LatestPlayer returns the last player to play a game.
func (ps *PlayerSync) LatestPlayer() (universal.Player, bool) {
	ps.mu.Lock()
	defer ps.mu.Unlock()

	player, ok := ps.fileData.Players[ps.fileData.LastPlayerID]
	return player, ok
}

// LoadPlayerByName loads and returns a Player struct by name. Returns nil if not found.
func (ps *PlayerSync) LoadPlayerByName(name string) (universal.Player, bool) {
	ps.mu.Lock()
	defer ps.mu.Unlock()

	for _, player := range ps.fileData.Players {
		if player.Name == name {
			return player, true
		}
	}

	return universal.Player{}, false
}

// SavePlayer saves the given Player's stats to the file.
func (ps *PlayerSync) SavePlayer(player universal.Player) error {
	ps.mu.Lock()
	defer ps.mu.Unlock()

	if player.Name == "" {
		return errors.New("player name is empty")
	}

	ps.fileData.LastPlayerID = player.ID()

	if player, ok := ps.fileData.Players[player.ID()]; !ok {
		ps.fileData.Players[player.ID()] = player
	}

	return ps.saveFile()
}

// SaveLatestPlayer sets the latest player by id and saves the file.
func (ps *PlayerSync) SaveLatestPlayer(id string) error {
	ps.mu.Lock()
	defer ps.mu.Unlock()

	ps.fileData.LastPlayerID = id
	return ps.saveFile()
}
