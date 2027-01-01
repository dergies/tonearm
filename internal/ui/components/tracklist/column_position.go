package tracklist

import (
	"strconv"

	. "codeberg.org/dergs/tonearm/pkg/schwifty/syntax"
	"codeberg.org/dergs/tonearm/pkg/tonearm"
	"codeberg.org/puregotk/puregotk/v4/gtk"
)

type positionColumn struct {
	position *gtk.Label
}

func (c *positionColumn) Setup(listItem *gtk.ListItem) {
	c.position = Label("").
		FontWeight(500).
		HAlign(gtk.AlignStartValue).
		HExpand(false).
		Margin(10).HPadding(10)()
}

func (c *positionColumn) Bind(position int, track tonearm.Track) {
	c.position.SetText(strconv.Itoa(position + 1))
}

func (c *positionColumn) Unbind() {
	c.position.SetText("")
}

func (c *positionColumn) Teardown() {
}

func (c *positionColumn) Widget() *gtk.Widget {
	return &c.position.Widget
}

func PositionColumn() Column {
	return &positionColumn{}
}
