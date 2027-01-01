package tracklist

import (
	"slices"
	"sync"

	"codeberg.org/dergs/tonearm/internal/g"
	"codeberg.org/dergs/tonearm/internal/player"
	"codeberg.org/dergs/tonearm/pkg/schwifty"
	"codeberg.org/dergs/tonearm/pkg/schwifty/callback"
	"codeberg.org/dergs/tonearm/pkg/schwifty/factory"
	"codeberg.org/dergs/tonearm/pkg/schwifty/state"
	. "codeberg.org/dergs/tonearm/pkg/schwifty/syntax"
	"codeberg.org/dergs/tonearm/pkg/schwifty/tracking"
	"codeberg.org/dergs/tonearm/pkg/tonearm"
	"codeberg.org/puregotk/puregotk/v4/gio"
	"codeberg.org/puregotk/puregotk/v4/gobject"
	"codeberg.org/puregotk/puregotk/v4/gtk"
)

type TrackList struct {
	schwifty.Widget

	clickHandler  func(track tonearm.Track, position int)
	store         *gio.ListStore
	trackList     []tonearm.Track
	trackListLock sync.Mutex

	dragContext    tracklistDragContext
	factoryContext tracklistFactoryContext
}

func (t *TrackList) AddTrack(track tonearm.Track) {
	t.spliceTracks(len(t.trackList), 0, track)
}

func (t *TrackList) BindTracks(state *state.State[[]tonearm.Track]) {
	id := state.AddCallback(t.syncTracks)
	t.Widget = t.ConnectDestroy(func(gtk.Widget) {
		state.RemoveCallback(id)
	})
}

func (t *TrackList) Clear() {
	t.store.RemoveAll()
	t.trackList = make([]tonearm.Track, 0)
}

func (t *TrackList) SetClickHandler(cb func(track tonearm.Track, position int)) {
	t.clickHandler = cb
}

func (t *TrackList) syncTracks(next []tonearm.Track) {
	t.trackListLock.Lock()
	defer t.trackListLock.Unlock()

	shared := min(len(t.trackList), len(next))
	for i := range shared {
		if t.trackList[i] != next[i] {
			t.spliceTracks(i, 1, next[i])
		}
	}

	if len(t.trackList) != len(next) {
		t.spliceTracks(shared, len(t.trackList)-shared, next[shared:]...)
	}
}

func (t *TrackList) spliceTracks(start, remove int, tracks ...tonearm.Track) {
	t.trackList = slices.Replace(t.trackList, start, start+remove, tracks...)

	items := make([]gobject.Object, len(tracks))
	for i := range items {
		items[i] = gtk.NewStringObject("").Object
	}

	t.store.Splice(uint32(start), uint32(remove), items, uint32(len(items)))

	for i := range items {
		items[i].Unref()
	}
}

func NewTrackList(columnFuncs ...ColumnFunc) *TrackList {
	store := gio.NewListStore(gtk.StringObjectGLibType())
	tracking.SetFinalizer("ListStore", store)

	tracklist := &TrackList{
		store:     store,
		trackList: make([]tonearm.Track, 0),
		clickHandler: func(track tonearm.Track, position int) {
			player.PlayTrack(track)
		},

		dragContext: tracklistDragContext{
			sourceIndex: -1,
			targetIndex: -1,
		},
		factoryContext: tracklistFactoryContext{
			columnFuncs:      columnFuncs,
			columnSizeGroups: g.Map(columnFuncs, func(_ ColumnFunc) *gtk.SizeGroup { return SizeGroup(gtk.SizeGroupHorizontalValue)() }),
			rows:             make(map[uintptr]*TrackListRow),
		},
	}

	factory := factory.NewSignalListItemFactory().
		ConnectSetup(tracklist.onSetup).
		ConnectBind(tracklist.onBind).
		ConnectUnbind(tracklist.onUnbind).
		ConnectTeardown(tracklist.onTeardown)()

	listView := gtk.NewListView(gtk.NewNoSelection(tracklist.store), &factory.ListItemFactory)
	listView.SetSingleClickActivate(true)
	listView.SetOrientation(gtk.OrientationVerticalValue)

	listView.ConnectActivate(&callback.ListViewActivate)
	callback.HandleCallback(listView.Object, "activate", func(_ gtk.ListView, index uint32) {
		track := tracklist.trackList[index]
		tracklist.clickHandler(track, int(index))
	})

	tracklist.dragContext.listView = listView
	tracklist.Widget = ManagedWidget(&listView.Widget).WithCSSClass("tracklist")
	return tracklist
}
