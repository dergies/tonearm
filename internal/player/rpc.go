package player

import (
	"context"
	"sync"
	"time"

	"codeberg.org/dergs/tonearm/internal/settings"
	"codeberg.org/dergs/tonearm/internal/signals"
	discordrpc "codeberg.org/dergs/tonearm/pkg/discord-rpc"
)

// StartDiscord watches the preference on the application main loop.
func StartDiscord(ctx context.Context) {
	var cancel context.CancelFunc
	var session sync.Mutex
	settings.General().ConnectDiscordRPCChanged(func(enabled bool) {
		if !enabled {
			if cancel != nil {
				cancel()
				cancel = nil
			}
			return
		}
		if cancel != nil || ctx.Err() != nil {
			return
		}
		var runCtx context.Context
		runCtx, cancel = context.WithCancel(ctx)
		go func() {
			// Finish clearing the previous presence before publishing a new one.
			session.Lock()
			defer session.Unlock()
			runDiscord(runCtx)
		}()
	})
}

func runDiscord(ctx context.Context) {
	for ctx.Err() == nil {
		client, err := discordrpc.Dial(ctx, "1588382854147088566")
		if err == nil {
			publishPresence(ctx, client)
			if ctx.Err() != nil {
				clearCtx, cancel := context.WithTimeout(context.Background(), time.Second)
				if err := client.ClearActivity(clearCtx); err != nil {
					logger.Debug("Couldn't clear Discord activity", "error", err)
				}
				cancel()
			}
			client.Close()
		} else {
			logger.Debug("Discord unavailable", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(15 * time.Second):
		}
	}
}

func publishPresence(ctx context.Context, client *discordrpc.Client) {
	// Coalesce bursts of seeks and track changes without blocking signal handlers.
	changed := make(chan struct{}, 1)
	notify := func() bool {
		select {
		case changed <- struct{}{}:
		default:
		}
		return signals.Continue
	}
	trackSub := TrackChanged.OnLazy(func(*TrackChangedEvent) bool { return notify() })
	defer TrackChanged.Unsubscribe(trackSub)
	seekSub := Seeked.On(func(time.Duration) bool { return notify() })
	defer Seeked.Unsubscribe(seekSub)
	// Ignore position ticks so they don't continually restart the debounce timer.
	var previous PlaybackState
	stateSub := PlaybackStateChanged.OnLazy(func(state PlaybackState) bool {
		if state.Status == previous.Status && state.Loading == previous.Loading {
			return signals.Continue
		}
		previous = state
		return notify()
	})
	defer PlaybackStateChanged.Unsubscribe(stateSub)
	notify()

	var debounce <-chan time.Time
	for {
		select {
		case <-ctx.Done():
			return
		case <-client.Done():
			return
		case <-changed:
			debounce = time.After(500 * time.Millisecond)
		case <-debounce:
			debounce = nil
			// Read the settled position after a seek or resume, including seeks while paused.
			activity := buildActivity(TrackChanged.CurrentValue(), PlaybackStateChanged.CurrentValue(), time.Now())
			request, cancel := context.WithTimeout(ctx, 5*time.Second)
			err := client.SetActivity(request, activity)
			cancel()
			if err != nil {
				logger.Warn("Couldn't update Discord activity", "error", err)
				if request.Err() == context.DeadlineExceeded {
					return
				}
			}
		}
	}
}

func buildActivity(track *TrackChangedEvent, state PlaybackState, now time.Time) *discordrpc.Activity {
	if track == nil || track.Track == nil || state.Status == PlaybackStatusStopped {
		return nil
	}
	assets := &discordrpc.ActivityAssets{
		SmallImage: new("tonearm"),
		SmallText:  new("On Tonearm"),
		SmallURL:   new("https://dergs.dev/projects/tonearm"),
	}
	if album := track.Album(); album != nil {
		assets.LargeText = new(album.Title())
		assets.LargeURL = new(album.URL())
		if cover := album.Cover(120); cover != nil && cover.HasStatic() {
			assets.LargeImage = new(cover.Static())
		}
	}
	activity := &discordrpc.Activity{
		Name:              "Tonearm",
		Type:              discordrpc.Listening,
		Details:           new(track.Title()),
		DetailsURL:        new(track.URL()),
		CreatedAt:         discordrpc.Timestamp(now.Add(-state.Position)),
		StatusDisplayType: new(discordrpc.Details),
		Assets:            assets,
	}
	if state.Status == PlaybackStatusPaused {
		activity.Details = new("Paused · " + track.Title())
	} else if !state.Loading {
		start := now.Add(-state.Position)
		activity.Timestamps = &discordrpc.Timestamps{
			Start: discordrpc.Timestamp(start),
			End:   discordrpc.Timestamp(start.Add(track.Duration())),
		}
	}
	if artists := track.Artists(); len(artists) > 0 {
		activity.State = new(artists[0].Title())
		activity.StateURL = new(artists[0].URL())
	}
	return activity
}
