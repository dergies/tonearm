package tracklist

import (
	. "codeberg.org/dergs/tonearm/pkg/schwifty/syntax"
	"codeberg.org/dergs/tonearm/pkg/tonearm"
	"codeberg.org/puregotk/puregotk/v4/gtk"
	"codeberg.org/puregotk/puregotk/v4/pango"
)

type titleColumn struct {
	container *gtk.Box
	title     *gtk.Label
}

func (c *titleColumn) Setup(listItem *gtk.ListItem) {
	c.title = Label("").
		FontWeight(500).
		Ellipsis(pango.EllipsizeEndValue).
		HAlign(gtk.AlignStartValue)()
	c.container = VStack(c.title).
		Spacing(3).
		VAlign(gtk.AlignCenterValue).
		HAlign(gtk.AlignStartValue).
		HExpand(true).
		Margin(10)()
}

func (c *titleColumn) Bind(position int, track tonearm.Track) {
	c.title.SetText(tonearm.FormatTitle(track))
}

func (c *titleColumn) Unbind() {
	c.title.SetText("")
}

func (c *titleColumn) Teardown() {
}

func (c *titleColumn) Widget() *gtk.Widget {
	return &c.container.Widget
}

func TitleColumn() Column {
	return &titleColumn{}
}
