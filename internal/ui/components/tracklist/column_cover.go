package tracklist

import (
	"context"

	"codeberg.org/dergs/tonearm/internal/resources"
	"codeberg.org/dergs/tonearm/internal/settings"
	"codeberg.org/dergs/tonearm/internal/ui/helpers"
	"codeberg.org/dergs/tonearm/pkg/schwifty"
	"codeberg.org/dergs/tonearm/pkg/schwifty/state"
	. "codeberg.org/dergs/tonearm/pkg/schwifty/syntax"
	"codeberg.org/dergs/tonearm/pkg/tonearm"
	"codeberg.org/puregotk/puregotk/v4/gtk"
)

type coverColumn struct {
	cover      *gtk.Image
	cancelFunc context.CancelFunc
	state      *state.State[schwifty.Paintable]
}

func (c *coverColumn) Setup(listItem *gtk.ListItem) {
	c.cover = Image().
		BindPaintable(c.state).
		PixelSize(54).
		HExpand(false).
		VExpand(false).
		CornerRadius(10).
		Margin(10).
		HAlign(gtk.AlignStartValue).
		Overflow(gtk.OverflowHiddenValue)()
}

func (c *coverColumn) Bind(position int, track tonearm.Track) {
	cover := track.Cover(80)
	if settings.Performance().AllowTracklistImages() {
		c.cancelFunc = helpers.RenderCover(cover, c.state, true)
	}
}

func (c *coverColumn) Unbind() {
	if c.cancelFunc != nil {
		c.cancelFunc()
		c.cancelFunc = nil
	}
	c.state.SetValue(resources.MissingAlbum())
}

func (c *coverColumn) Teardown() {
}

func (c *coverColumn) Widget() *gtk.Widget {
	return &c.cover.Widget
}

func CoverColumn() Column {
	return &coverColumn{
		state: state.NewStateful(resources.MissingAlbum()),
	}
}
