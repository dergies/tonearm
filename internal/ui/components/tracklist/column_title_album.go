package tracklist

import (
	. "codeberg.org/dergs/tonearm/pkg/schwifty/syntax"
	"codeberg.org/dergs/tonearm/pkg/tonearm"
	"codeberg.org/puregotk/puregotk/v4/gtk"
	"codeberg.org/puregotk/puregotk/v4/pango"
)

type titleAlbumColumn struct {
	container  *gtk.Box
	titleLabel *gtk.Label
	albumLabel *gtk.Label
}

func (c *titleAlbumColumn) Setup(listItem *gtk.ListItem) {
	c.titleLabel = Label("").
		FontWeight(500).
		Ellipsis(pango.EllipsizeEndValue).
		HAlign(gtk.AlignStartValue)()
	c.albumLabel = Label("").
		WithCSSClass("dimmed").
		Ellipsis(pango.EllipsizeEndValue).
		HAlign(gtk.AlignStartValue)()
	c.container = VStack(c.titleLabel, c.albumLabel).
		Spacing(3).
		VAlign(gtk.AlignCenterValue).
		HAlign(gtk.AlignStartValue).
		HExpand(true).
		Margin(10)()
}

func (c *titleAlbumColumn) Bind(position int, track tonearm.Track) {
	c.titleLabel.SetText(tonearm.FormatTitle(track))
	c.albumLabel.SetText(track.Album().Title())
}

func (c *titleAlbumColumn) Unbind() {
	c.titleLabel.SetText("")
	c.albumLabel.SetText("")
}

func (c *titleAlbumColumn) Teardown() {
}

func (c *titleAlbumColumn) Widget() *gtk.Widget {
	return &c.container.Widget
}

func TitleAlbumColumn() Column {
	return &titleAlbumColumn{}
}
