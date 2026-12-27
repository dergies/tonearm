package signals

type StatelessSignal[T any] struct {
	Signal[T]
}

func NewStatelessSignal[T any]() *StatelessSignal[T] {
	return &StatelessSignal[T]{
		Signal: NewSignal[T](),
	}
}
