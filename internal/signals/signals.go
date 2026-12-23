package signals

import (
	"maps"
	"sync"
	"sync/atomic"

	"github.com/google/uuid"
)

const (
	Continue    = false
	Unsubscribe = true
)

type Subscription struct {
	id      uuid.UUID
	removed atomic.Bool
}

type Signal[T any] struct {
	mutex       sync.Mutex
	handlers    map[*Subscription]func(T) bool
	notifyMutex sync.Mutex
}

func (b *Signal[T]) On(handler func(T) bool) *Subscription {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	sub := &Subscription{id: uuid.New(), removed: atomic.Bool{}}
	b.handlers[sub] = handler
	return sub
}

func (b *Signal[T]) Unsubscribe(sub *Subscription) {
	if sub == nil || sub.removed.Load() {
		return
	}

	b.mutex.Lock()
	defer b.mutex.Unlock()
	sub.removed.Store(true)
	delete(b.handlers, sub)
}

func (b *Signal[T]) Notify(value T) {
	b.mutex.Lock()
	handlers := maps.Clone(b.handlers)
	b.mutex.Unlock()

	b.notifyMutex.Lock()
	defer b.notifyMutex.Unlock()

	for sub, handler := range handlers {
		if sub.removed.Load() {
			continue
		}
		if handler(value) {
			b.Unsubscribe(sub)
		}
	}
}

func NewSignal[T any]() Signal[T] {
	return Signal[T]{
		handlers: make(map[*Subscription]func(T) bool),
	}
}

func ContinueIf(condition bool) bool {
	if condition {
		return Continue
	}
	return Unsubscribe
}
