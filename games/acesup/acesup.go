package acesup

import (
	"context"

	"gogames/internal/storage"
	"gogames/internal/universal"
)

type AcesUp struct {
	ctx    context.Context
	closer func()
	log    *universal.Log
	game   *Game
	player universal.Player
}

func New(storage *storage.FileHandler, player universal.Player) AcesUp {
	ctx, closer := context.WithCancel(context.Background())

	return AcesUp{
		ctx:    ctx,
		closer: closer,
		log:    universal.NewLog(),
		game:   NewGame(storage, player),
	}
}

func (app AcesUp) Run() error {
	// for i := range 100 {
	// menu.count = i
	// app.log.Reset()
	// app.log.Write(menu)
	// app.log.Flush()
	// }

	return nil
}

func (app AcesUp) Close() {
	app.closer()
}
