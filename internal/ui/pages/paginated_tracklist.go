package pages

import (
	"codeberg.org/dergs/tonearm/internal/ui/components"
	"codeberg.org/dergs/tonearm/internal/ui/components/tracklist"
	"codeberg.org/dergs/tonearm/pkg/schwifty"
	"codeberg.org/dergs/tonearm/pkg/tonearm"
)

func NewPaginatedTracklistPage(
	paginator tonearm.Paginator[tonearm.Track],
	styleFactory func(*tracklist.TrackList) schwifty.BaseWidgetable,
	columns ...tracklist.ColumnFunc,
) (schwifty.ScrolledWindow, error) {
	firstPage, err := paginator.NextPage()
	if err != nil {
		return nil, err
	}

	list := tracklist.NewTrackList(columns...)
	appendTracks := func(tracks []tonearm.Track) {
		for _, track := range tracks {
			list.AddTrack(track)
		}
	}
	appendTracks(firstPage)
	list.Widget = list.WithCSSClass("page")
	child := components.MainContentScrollable(styleFactory(list))
	return paginatedWindow(child, paginator.IsConsumed, paginator.NextPage, appendTracks), nil
}
