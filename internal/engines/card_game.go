package engines

import (
	"time"

	"gogames/internal/storage"
	"gogames/internal/universal"
)

type GameState int

const (
	Paused GameState = iota
	InGame
	Finished
	InMenu
	Quit
)

type CardGame[T any] struct {
	name       string
	Storage    *storage.FileHandler
	History    *universal.History[T]
	Player     universal.Player
	state      GameState
	pausedTime int64
	startTime  int64
}

func NewCardGame[T any](name string, storage *storage.FileHandler, player universal.Player) *CardGame[T] {
	game := CardGame[T]{
		name:    name,
		Storage: storage,
		History: universal.NewHistory[T](),
		Player:  player,
		state:   InMenu,
	}

	return &game
}

func (g CardGame[T]) Undo() {
	if g.History.CanUndo() {
		g.History.Pop()
		g.Storage.SaveGameState(g.name, g.History)
	}
}

// TODO: make generic
// applyHistory sets the game to a specific historic state.
func (g *CardGame[T]) applyState(state T) {
	g.History.Push(state)
	g.SaveState(state)
}

// saveHistory saves the current state of the game.
func (g *CardGame[T]) SaveState(state T) {
	g.Storage.SaveGameState(g.name, g.History)

	// state := HistoricState{
	// 	Score:        g.Player.State(),
	// 	Deck:         g.deck.State(),
	// 	DiscardPiles: g.discardPiles.State(),
	// }
}

// // SetGameState sets the current state of the game.
// func (g *CardGame[T]) setGameState(state GameState) {
// 	g.gameState = state
// }

// func (g *CardGame[T]) getLastPlayer() string {
// 	name, ok := g.History.GetLastPlayerByName()
// 	if !ok {
// 		return DefaultPlayerName
// 	}

// 	return name
// }

// func (g *CardGame[T]) getPlayer() Player {
// 	return g.Player
// }

// def getPlayer(self):
// 	return self.__player

// func (g *CardGame[T]) getPlayerStats() [][]string {
// 	stats := g.Player.GetAllStats(false)
// 	stats["time"] = "" // convert time??
// 	table := [][]string{}
// 	for key, stat := range stats {
// 		table = append(table, []string{key, stat})
// 	}
// 	return table
// }

// def getPlayerStats(self):
// 	stats = self.__player.getAllStats(options=False)

// 	# Pretty print time
// 	stats['time'] = time.strftime("%M:%S", time.gmtime(int(stats['time'])))

// 	table = []
// 	for stat in stats:
// 		table.append([
// 			stat,
// 			stats[stat]
// 		])
// 	return table

// ##
// # Sets the current game status to running
// ##
func (g *CardGame[T]) NewGame() {
	g.state = InGame
	g.History.Reset()
	g.ResetTimer()
	g.StartTimer()
}

func (g *CardGame[T]) IsInGame() bool {
	return g.state == InGame
}

func (g *CardGame[T]) IsPaued() bool {
	return g.state == Paused
}

func (g *CardGame[T]) IsFinished() bool {
	return g.state == Paused
}

func (g *CardGame[T]) IsInMenu() bool {
	return g.state == InMenu
}

func (g *CardGame[T]) IsQuit() bool {
	return g.state == Quit
}

// ##
// # Sets the current game status to paused
// ##
func (g *CardGame[T]) PauseGame() {
	// g.Player.AddTo("time", g.pauseTimer())
	g.state = Paused
}

// ##
// # Sets the current game status to finished
// ##
func (g *CardGame[T]) EndGame(didPlayerWin bool) {
	g.state = Finished

	if didPlayerWin {
		g.Player.GamesWon += 1
	} else {
		g.Player.GamesLost += 1
	}
	// g.Player.AddTo("time", g.pauseTimer())
	g.SavePlayer(g.Player)
}

func (g *CardGame[T]) QuitGame() {
	g.state = Quit
	g.SavePlayer(g.Player)
}

// ##
// # Saves the active Player to file
// ##
func (g *CardGame[T]) SavePlayer(player universal.Player) {
	g.Storage.SavePlayer(player)
}

// // ##
// // # Returns the 10 top scores from file
// // ##
// func (g *CardGame[T]) GetTopScores() []string {
// 	scores := g.Storage.GetScores(g.name)
// 	sort.Sort(scores)
// 	return scores[:10]
// }

// // ##
// // # Returns the 10 top times from file
// // ##
// func (g *CardGame[T]) GetTopTimes() []string {
// 	times := g.Storage.GetTimes(g.name)
// 	sort.Sort(times)
// 	return times[:10]
// }

// ##
// # Returns the current game status
// ##
func (g *CardGame[T]) GetGameRunningState() GameState {
	return g.state
}

// ##
// # Adds a static number of points when winning the game
// ##
func (g *CardGame[T]) AddGameWonPoints() {
	g.Player.Scores[g.name] = append(g.Player.Scores[g.name], universal.Score{Value: 100, CreatedAt: time.Now()})
}

func (g *CardGame[T]) GetCurrentTime() int64 {
	return time.Now().Unix() - g.startTime
}

func (g *CardGame[T]) ResetTimer() {
	g.startTime = 0
	g.pausedTime = 0
}

func (g *CardGame[T]) StartTimer() {
	var diff int64
	if g.pausedTime > 0 {
		diff = g.pausedTime - g.startTime
	}
	g.pausedTime = 0
	g.startTime = time.Now().Unix() - diff
}

func (g *CardGame[T]) PauseTimer() int64 {
	g.pausedTime = time.Now().Unix()
	return g.pausedTime - g.startTime
}
