package tracklist

import (
	. "codeberg.org/dergs/tonearm/pkg/schwifty/syntax"
	"codeberg.org/dergs/tonearm/pkg/tidalapi"
	"codeberg.org/dergs/tonearm/pkg/tonearm"
	"codeberg.org/puregotk/puregotk/v4/gtk"
)

type durationColumn struct {
	duration *gtk.Label
}

func (c *durationColumn) Setup(listItem *gtk.ListItem) {
	c.duration = Label("").Margin(10)()
	c.duration.SetWidthChars(8)
	c.duration.SetXalign(1)
}

func (c *durationColumn) Bind(position int, track tonearm.Track) {
	c.duration.SetText(tidalapi.FormatDuration(track.Duration()))
}

func (c *durationColumn) Unbind() {
	c.duration.SetText("")
}

func (c *durationColumn) Teardown() {
}

func (c *durationColumn) Widget() *gtk.Widget {
	return &c.duration.Widget
}

func DurationColumn() Column {
	return &durationColumn{}
}
