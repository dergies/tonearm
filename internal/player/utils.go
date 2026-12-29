package player

import (
	"fmt"

	"codeberg.org/dergs/tonearm/internal/player/statemachine"
	"codeberg.org/dergs/tonearm/pkg/tonearm"
)

func nextTrack(peek bool) (tonearm.Track, bool, error) {
	currentTrack := statemachine.TrackChanged.CurrentValue()
	repeatMode := RepeatModeChanged.CurrentValue()

	// Only repeat the current track if we have one. Starting a new
	// tracklist clears the current track but keeps the repeat mode.
	if repeatMode == RepeatModeTrack && currentTrack != nil {
		return currentTrack, true, nil
	}

	// Otherwise, keep fetching tracks from the queue until we find
	// a streamable track or the queue is empty.
	nextTrack := getNextTrackFromQueue(true)
	for nextTrack != nil && !nextTrack.IsStreamable() {
		getNextTrackFromQueue(false)
		nextTrack = getNextTrackFromQueue(true)
	}
	if !peek {
		getNextTrackFromQueue(false)
	}

	return nextTrack, false, nil
}

func previousTrack(peek bool) (tonearm.Track, error) {
	currentTrack := statemachine.TrackChanged.CurrentValue()
	repeatMode := RepeatModeChanged.CurrentValue()
	if repeatMode == RepeatModeTrack && currentTrack != nil {
		return currentTrack, nil
	}

	historyTrack := History.Peek()
	if !peek {
		historyTrack = History.Pop()
	}

	if historyTrack != nil {
		return historyTrack, nil
	}

	return nil, fmt.Errorf("no previous track available")
}
