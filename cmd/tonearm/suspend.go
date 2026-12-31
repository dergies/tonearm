package main

import (
	"log/slog"
	"sync/atomic"

	"codeberg.org/dergs/tonearm/internal/gettext"
	"codeberg.org/dergs/tonearm/internal/player"
	"codeberg.org/dergs/tonearm/internal/settings"
	"codeberg.org/dergs/tonearm/internal/signals"
	"codeberg.org/dergs/tonearm/pkg/schwifty"
	"codeberg.org/puregotk/puregotk/v4/gio"
	"codeberg.org/puregotk/puregotk/v4/gtk"
)

func installSuspendInhibitor(app *gtk.Application) {
	var cookie uint32
	var enabled bool
	update := func() {
		playing := player.PlaybackStateChanged.CurrentValue().Status == player.PlaybackStatusPlaying
		if enabled && playing {
			if cookie == 0 {
				cookie = app.Inhibit(nil, gtk.ApplicationInhibitSuspendValue, gettext.Get("Playing music"))
				if cookie == 0 {
					slog.Warn("Could not prevent system suspend during playback")
				}
			}
		} else if cookie != 0 {
			app.Uninhibit(cookie)
			cookie = 0
		}
	}

	var wasPlaying atomic.Bool
	sub := player.PlaybackStateChanged.On(func(state player.PlaybackState) bool {
		playing := state.Status == player.PlaybackStatusPlaying
		if wasPlaying.Swap(playing) != playing {
			schwifty.OnMainThreadOncePure(update)
		}
		return signals.Continue
	})
	settings.Playback().ConnectPreventSuspendChanged(func(value bool) {
		enabled = value
		update()
	})
	app.ConnectShutdown(new(func(gio.Application) {
		player.PlaybackStateChanged.Unsubscribe(sub)
		enabled = false
		update()
	}))
}
