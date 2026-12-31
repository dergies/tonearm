package player

import (
	"math"
	"strconv"

	"codeberg.org/dergs/tonearm/internal/gettext"
	"codeberg.org/dergs/tonearm/internal/player"
	"codeberg.org/dergs/tonearm/internal/signals"
	"codeberg.org/dergs/tonearm/pkg/schwifty"
	"codeberg.org/dergs/tonearm/pkg/schwifty/state"
	. "codeberg.org/dergs/tonearm/pkg/schwifty/syntax"
	"codeberg.org/puregotk/puregotk/v4/gtk"
)

var (
	volumeState     = state.NewStateful(1.0)
	volumeIconState = state.NewStateful("speaker-3-symbolic")
)

func init() {
	player.VolumeChanged.On(func(volume float64) bool {
		schwifty.OnMainThreadOncePure(func() {
			// Cube root the volume to account for the logarithmic nature of human volume perception
			realVolume := math.Pow(volume, 1.0/3.0)
			volumeState.SetValue(realVolume)
			if realVolume == 0 {
				volumeIconState.SetValue("speaker-0-symbolic")
			} else {
				level := int(max(1, min(3, realVolume*3)))
				volumeIconState.SetValue("speaker-" + strconv.Itoa(level) + "-symbolic")
			}
		})
		return signals.Continue
	})
}

func controlsVolumeSlider() schwifty.Popover {
	return Popover(
		Scale(gtk.OrientationVerticalValue).
			Inverted(true).
			Range(0, 1).
			MinHeight(100).
			HExpand(true).
			CSS(`scale:active { background-color: transparent; }`).
			BindValue(volumeState).
			Controller(func() *gtk.EventController {
				ctrl := gtk.NewEventControllerScroll(gtk.EventControllerScrollVerticalValue | gtk.EventControllerScrollPhysicalDirectionValue)
				ctrl.ConnectScroll(new(func(_ gtk.EventControllerScroll, dx, dy float64) bool {
					val := volumeState.Value() - dy/10
					val = math.Min(val, 1)
					val = math.Max(val, 0)

					player.SetVolume(math.Pow(val, 3))
					return true
				}))
				return &ctrl.EventController
			}()).
			ConnectChangeValue(func(r gtk.Range, st gtk.ScrollType, value float64) bool {
				// Cube the value to account for the logarithmic nature of human volume perception
				player.SetVolume(math.Pow(value, 3))
				return false
			}),
	)
}

func controlsVolumeMenu() schwifty.MenuButton {
	return MenuButton().
		TooltipText(gettext.Get("Volume")).
		Popover(controlsVolumeSlider()).
		BindIconName(volumeIconState).
		WithCSSClass("flat")
}
