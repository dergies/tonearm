package search

import (
	"codeberg.org/dergs/tonearm/internal/gettext"
	"codeberg.org/dergs/tonearm/internal/services/tidal/openapi"
	"codeberg.org/dergs/tonearm/internal/ui/components"
	"codeberg.org/dergs/tonearm/internal/ui/components/horizontal_list"
	"codeberg.org/dergs/tonearm/internal/ui/components/media_card"
	"codeberg.org/dergs/tonearm/internal/ui/components/tracklist"
	"codeberg.org/dergs/tonearm/pkg/schwifty"
	. "codeberg.org/dergs/tonearm/pkg/schwifty/syntax"
	modelopenapi "codeberg.org/dergs/tonearm/pkg/tidalapi/models/openapi"
	"codeberg.org/puregotk/puregotk/v4/gtk"
)

func TopHits(searchResults *modelopenapi.SearchResult) schwifty.Box {
	var topElements []any

	if artists := searchResults.Included.Artists(searchResults.Data[0].Relationships.TopHits.Data...); len(artists) > 0 {
		artistList := horizontal_list.NewHorizontalList(gettext.Get("Artists")).SetPageMargin(40).SetViewAllRoute("search/" + searchResults.Data[0].ID + "/artists")
		for _, artist := range artists {
			artistList.Append(media_card.NewArtist(openapi.NewArtistInfo(artist)))
		}
		topElements = append(topElements, artistList)
	}

	if albums := searchResults.Included.Albums(searchResults.Data[0].Relationships.TopHits.Data...); len(albums) > 0 {
		albumList := horizontal_list.NewHorizontalList(gettext.Get("Albums")).SetPageMargin(40).SetViewAllRoute("search/" + searchResults.Data[0].ID + "/albums")
		for _, album := range albums {
			albumList.Append(media_card.NewAlbum(openapi.NewAlbum(album)))
		}
		topElements = append(topElements, albumList)
	}

	if playlists := searchResults.Included.Playlists(searchResults.Data[0].Relationships.TopHits.Data...); len(playlists) > 0 {
		playlistList := horizontal_list.NewHorizontalList(gettext.Get("Playlists")).SetPageMargin(40).SetViewAllRoute("search/" + searchResults.Data[0].ID + "/playlists")
		for _, playlist := range playlists {
			playlistList.Append(media_card.NewPlaylist(openapi.NewPlaylist(playlist)))
		}
		topElements = append(topElements, playlistList)
	}

	if tracks := searchResults.Included.Tracks(searchResults.Data[0].Relationships.TopHits.Data...); len(tracks) > 0 {
		trackList := tracklist.NewTrackList(
			tracklist.CoverColumn, tracklist.GroupColumn(tracklist.TitleAlbumColumn, tracklist.ArtistsColumn),
			tracklist.DurationColumn, tracklist.ControlsColumn,
		)
		for _, track := range tracks {
			trackList.AddTrack(openapi.NewTrack(track))
		}
		topElements = append(topElements, VStack(
			components.NewRowTitle().SetTitle(gettext.Get("Tracks")).SetViewAllRoute("search/"+searchResults.Data[0].ID+"/tracks"),
			trackList,
		).HMargin(40))
	}
	topElements = append(topElements, Spacer())

	return VStack(
		topElements...,
	).Spacing(25).VMargin(20).VAlign(gtk.AlignStartValue)
}
