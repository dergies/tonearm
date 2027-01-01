package tracklist

import (
	"fmt"
	"log/slog"

	"codeberg.org/dergs/tonearm/internal/gettext"
	"codeberg.org/dergs/tonearm/internal/state"
	favouritebutton "codeberg.org/dergs/tonearm/internal/ui/components/favourite_button"
	. "codeberg.org/dergs/tonearm/pkg/schwifty/syntax"
	"codeberg.org/dergs/tonearm/pkg/tonearm"
	"codeberg.org/puregotk/puregotk/v4/adw"
	"codeberg.org/puregotk/puregotk/v4/gio"
	"codeberg.org/puregotk/puregotk/v4/glib"
	"codeberg.org/puregotk/puregotk/v4/gtk"
)

var logger = slog.With("module", "components/tracklist")

type lightArtist struct {
	Name string
	ID   string
}

type controlsColumn struct {
	menu                    *gio.Menu
	favoriteButtonContainer *adw.Bin
	queueButton             *gtk.Button
	buttonRow               *gtk.Box
}

func (c *controlsColumn) Setup(listItem *gtk.ListItem) {
	c.menu = gio.NewMenu()

	c.favoriteButtonContainer = Bin()()
	c.queueButton = Button().
		TooltipText(gettext.Get("Add to Queue")).
		IconName("queue-symbolic").
		HAlign(gtk.AlignCenterValue).
		VAlign(gtk.AlignCenterValue).
		ActionName("win.player.queue-track").
		ActionTargetValue(glib.NewVariantString("")).
		WithCSSClass("flat")()

	popover := gtk.NewPopoverMenuFromModel(&c.menu.MenuModel)
	c.buttonRow = HStack(
		c.favoriteButtonContainer,
		c.queueButton,
		MenuButton().
			TooltipText(gettext.Get("More…")).
			IconName("view-more-symbolic").
			HAlign(gtk.AlignCenterValue).
			VAlign(gtk.AlignCenterValue).
			Popover(popover).
			WithCSSClass("flat"),
	).
		Margin(10).
		HAlign(gtk.AlignEndValue)()
	popover.Unref()
}

func (c *controlsColumn) Bind(position int, track tonearm.Track) {
	c.queueButton.SetActionTargetValue(glib.NewVariantString(track.ID()))

	// HACK: Favorite Button cannot currently be re-bound to another track
	c.favoriteButtonContainer.SetChild(
		favouritebutton.
			FavouriteButton(state.TracksCache, track.ID()).
			HAlign(gtk.AlignCenterValue).
			VAlign(gtk.AlignCenterValue).
			ToGTK(),
	)

	albumItem := gio.NewMenuItem(gettext.Get("Navigate to Album"), "win.route.album")
	albumItem.SetActionAndTargetValue("win.route.album", glib.NewVariantString(track.Album().ID()))
	c.menu.AppendItem(albumItem)
	albumItem.Unref()

	if len(track.Artists()) > 1 {
		artistMenu := gio.NewMenu()
		for _, artist := range track.Artists() {
			artistItem := gio.NewMenuItem(fmt.Sprintf(gettext.Get("Navigate to %s"), artist.Title()), "win.route.artist")
			artistItem.SetActionAndTargetValue("win.route.artist", glib.NewVariantString(artist.ID()))
			artistMenu.AppendItem(artistItem)
			artistItem.Unref()
		}
		c.menu.AppendSubmenu(gettext.Get("Navigate to Artist"), &artistMenu.MenuModel)
		artistMenu.Unref()
	} else if len(track.Artists()) == 1 {
		artistItem := gio.NewMenuItem(gettext.Get("Navigate to Artist"), "win.route.artist")
		artistItem.SetActionAndTargetValue("win.route.artist", glib.NewVariantString(track.Artists()[0].ID()))
		c.menu.AppendItem(artistItem)
		artistItem.Unref()
	}

}

func (c *controlsColumn) Unbind() {
	c.queueButton.SetActionTargetValue(glib.NewVariantString(""))
	c.favoriteButtonContainer.SetChild(nil)
	c.menu.RemoveAll()
}

func (c *controlsColumn) Teardown() {
	c.menu.Unref()
}

func (c *controlsColumn) Widget() *gtk.Widget {
	return &c.buttonRow.Widget
}

func ControlsColumn() Column {
	return &controlsColumn{}
}
