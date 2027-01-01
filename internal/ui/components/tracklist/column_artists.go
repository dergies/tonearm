package tracklist

import (
	"strings"

	. "codeberg.org/dergs/tonearm/pkg/schwifty/syntax"
	"codeberg.org/dergs/tonearm/pkg/tonearm"
	"codeberg.org/puregotk/puregotk/v4/gtk"
	"codeberg.org/puregotk/puregotk/v4/pango"
)

type artistsColumn struct {
	container *gtk.Box
	artists   *gtk.Label
}

func (c *artistsColumn) Setup(listItem *gtk.ListItem) {
	c.artists = Label("").
		HAlign(gtk.AlignStartValue).
		VAlign(gtk.AlignCenterValue).
		Margin(10).
		Ellipsis(pango.EllipsizeEndValue).
		HExpand(true)()
	c.container = VStack(c.artists).
		Spacing(3).
		VAlign(gtk.AlignCenterValue).
		HAlign(gtk.AlignStartValue).
		HExpand(true).
		Margin(10)()
}

func (c *artistsColumn) Bind(position int, track tonearm.Track) {
	c.artists.SetText(strings.Join(track.Artists().Names(), ", "))
}

func (c *artistsColumn) Unbind() {
	c.artists.SetText("")
}

func (c *artistsColumn) Teardown() {}

func (c *artistsColumn) Widget() *gtk.Widget {
	return &c.container.Widget
}

func ArtistsColumn() Column {
	return &artistsColumn{}
}
