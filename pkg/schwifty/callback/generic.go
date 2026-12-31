package callback

import (
	"log/slog"
	"maps"
	"reflect"
	"slices"
	"sync"

	"codeberg.org/puregotk/puregotk/v4/gobject"
)

var (
	logger              = slog.With("library", "schwifty", "module", "callback")
	shouldLogLifecycle  = false
	widgetCallbacks     = make(map[uintptr]map[string]map[int]any)
	widgetCallbacksLock = sync.RWMutex{}
	nextCallbackId      int
)

func CallbackHandler[T any](object gobject.Object, signal string, args ...any) []T {
	object.Ref()
	defer object.Unref()

	// Collect a copy of the current callbacks for this signal
	widgetCallbacksLock.RLock()
	signalCallbacks := slices.Collect(
		maps.Values(widgetCallbacks[object.GoPointer()][signal]),
	)
	widgetCallbacksLock.RUnlock()

	if len(signalCallbacks) == 0 {
		return nil
	}

	var returnValues []T

	reflectArgs := make([]reflect.Value, len(args))
	for i, arg := range args {
		reflectArgs[i] = reflect.ValueOf(arg)
	}

	for _, callback := range signalCallbacks {
		if result := reflect.ValueOf(callback).Call(reflectArgs); len(result) > 0 {
			returnValues = append(returnValues, result[0].Interface().(T))
		}
	}

	if shouldLogLifecycle {
		logger.Debug("executed callback", "ptr", object.GoPointer(), "signal", signal, "handlers", len(signalCallbacks))
	}
	return returnValues
}

func HandleCallback(object gobject.Object, signal string, callback any) int {
	object.Ref()
	defer object.Unref()
	widgetCallbacksLock.Lock()
	defer widgetCallbacksLock.Unlock()

	id := object.GoPointer()

	// Check if the widget has any callbacks registered
	allCallbacks, ok := widgetCallbacks[id]
	if !ok {
		allCallbacks = make(map[string]map[int]any)
	}

	// Check if the signal has any callbacks registered
	signalCallbacks, ok := allCallbacks[signal]
	if !ok {
		signalCallbacks = make(map[int]any)
	}

	// Add the callback to the list of callbacks for the signal
	callbackId := nextCallbackId
	nextCallbackId++

	signalCallbacks[callbackId] = callback
	allCallbacks[signal] = signalCallbacks
	widgetCallbacks[id] = allCallbacks
	if shouldLogLifecycle {
		logger.Debug("registered callback", "ptr", object.GoPointer(), "signal", signal)
	}
	return callbackId
}

func HasCallback(object gobject.Object, signal string) bool {
	widgetCallbacksLock.RLock()
	defer widgetCallbacksLock.RUnlock()

	id := object.GoPointer()

	// Check if the widget has any callbacks registered
	allCallbacks, ok := widgetCallbacks[id]
	if !ok {
		return false
	}

	// Check if the signal has any callbacks registered
	signalCallbacks, ok := allCallbacks[signal]
	if !ok {
		return false
	}

	return len(signalCallbacks) > 0
}

func DeleteCallback(object gobject.Object, signal string, callbackId int) {
	widgetCallbacksLock.Lock()
	defer widgetCallbacksLock.Unlock()

	// Check if the widget has any callbacks registered
	allCallbacks, ok := widgetCallbacks[object.GoPointer()]
	if !ok {
		return
	}

	// Check if the signal has any callbacks registered
	signalCallbacks, ok := allCallbacks[signal]
	if !ok {
		return
	}

	// Delete the callback from the list of callbacks for the signal
	delete(signalCallbacks, callbackId)

	// If there are no callbacks left for this signal, remove the signals entire map
	if len(signalCallbacks) == 0 {
		delete(allCallbacks, signal)
	}

	// If there are no more callbacks left on the entire object, remove the objects entire map
	if len(allCallbacks) == 0 {
		delete(widgetCallbacks, object.GoPointer())
	}

	if shouldLogLifecycle {
		logger.Debug("deleted callback", "ptr", object.GoPointer(), "signal", signal, "id", callbackId)
	}
}

func DeleteCallbacks(objectPtr uintptr) {
	widgetCallbacksLock.Lock()
	defer widgetCallbacksLock.Unlock()
	delete(widgetCallbacks, objectPtr)
	if shouldLogLifecycle {
		logger.Debug("deleted all callbacks", "ptr", objectPtr)
	}
}

func SetLogLifecycle(enabled bool) {
	shouldLogLifecycle = enabled
}
