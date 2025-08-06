package universal

type History[T any] struct {
	states  []T
	canUndo bool
}

func NewHistory[T any](options ...HistoryOption[T]) *History[T] {
	record := History[T]{
		states: make([]T, 0),
	}
	ApplyOptions(&record, options...)

	return &record
}

func (r *History[T]) getStateChangeCount() int {
	return len(r.states)
}

func (r *History[T]) Latest() (T, bool) {
	if r.getStateChangeCount() == 0 {
		var v T
		return v, false
	}

	return r.states[r.getStateChangeCount()-1], true
}

func (r *History[T]) Push(state T) {
	r.states = append(r.states, state)
}

func (r *History[T]) Pop() (T, bool) {
	if r.getStateChangeCount() == 0 {
		var v T
		return v, false
	}

	last := r.getStateChangeCount() - 1
	state := r.states[last]
	r.states = r.states[:last]

	return state, true
}

func (r *History[T]) At(index int) (T, bool) {
	if index < 0 || r.getStateChangeCount() < index {
		var v T
		return v, false
	}

	return r.states[index], true
}

func (r *History[T]) ToggleUndos() {
	r.canUndo = !r.canUndo
}

func (r *History[T]) Reset() {
	r.states = make([]T, 0)
}

func (r *History[T]) CanUndo() bool {
	return r.canUndo
}

type HistoryOption[T any] = Option[*History[T]]

func HistoryInitialized[T any](state T) HistoryOption[T] {
	return func(recorder *History[T]) {
		recorder.states = []T{state}
	}
}

func HistoryCanUndo[T any]() HistoryOption[T] {
	return func(recorder *History[T]) {
		recorder.canUndo = true
	}
}
