package tracklist

import (
	"codeberg.org/dergs/tonearm/pkg/tonearm"
	"codeberg.org/puregotk/puregotk/v4/gtk"
)

type ColumnFunc func() Column

// Column is a single column inside a tracklist which can be
// individually setup, bound, unbound and torn down.
//
// It's designed to work well with GTK's ListItem lifecycle
type Column interface {
	// Setup will precreate the column's widgets without inserting any usable data.
	// The column at this point can be assumed to not be rendered anywhere.
	Setup(listItem *gtk.ListItem)

	// Bind will fill the pre-existing widgets with their data right before the
	// column will be presented on screen.
	Bind(position int, track tonearm.Track)

	// Unbind will remove all content from the widgets while leaving them intact
	// for another possible future bind call.
	Unbind()

	// Teardown will destroy all the widgets the column created during setup. No
	// resources created by the column should exist anymore when this function exits.
	Teardown()

	// Widget returns the currently held handle to the main widget it created, if any.
	Widget() *gtk.Widget
}
