package universal

type Option[T any] func(T)

func ApplyOptions[T any, O Option[T]](obj T, options ...O) {
	for _, opt := range options {
		opt(obj)
	}
}
