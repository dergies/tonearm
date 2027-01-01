package player

import (
	"context"
	"math"

	"codeberg.org/dergs/tonearm/internal/player"
	"codeberg.org/dergs/tonearm/internal/resources"
	"codeberg.org/dergs/tonearm/internal/signals"
	"codeberg.org/dergs/tonearm/internal/ui/components"
	"codeberg.org/dergs/tonearm/internal/ui/helpers"
	"codeberg.org/dergs/tonearm/pkg/schwifty"
	"codeberg.org/dergs/tonearm/pkg/schwifty/state"
	. "codeberg.org/dergs/tonearm/pkg/schwifty/syntax"
	"codeberg.org/dergs/tonearm/pkg/tonearm"
	"codeberg.org/puregotk/puregotk/v4/gtk"
)

var coverState = state.NewStateful[schwifty.Paintable](resources.MissingAlbum())

func init() {
	var cancel context.CancelFunc
	player.TrackChanged.On(func(trackInfo *player.TrackChangedEvent) bool {
		if cancel != nil {
			cancel()
			cancel = nil
		}
		if trackInfo != nil {
			cancel = helpers.RenderCover(trackInfo.Cover(math.MaxInt), coverState, false)
		} else {
			cancel = helpers.RenderCover(tonearm.NewURLCover("", ""), coverState, false)
		}
		return signals.Continue
	})
}

func trackCover() schwifty.Picture {
	return components.SquirclePicture(
		Picture().
			BindPaintable(coverState).HExpand(true).
			HAlign(gtk.AlignCenterValue).
			ConnectConstruct(func(p *gtk.Picture) {
				controller := gtk.NewGestureClick()
				controller.ConnectPressed(new(func(gtk.GestureClick, int32, float64, float64) {
					components.GetMediaViewer().ShowFile(coverState.Value())
				}))
				p.AddController(&controller.EventController)
			}),
	)
}
