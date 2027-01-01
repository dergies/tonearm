package tracklist

import (
	"codeberg.org/dergs/tonearm/internal/player"
	"codeberg.org/dergs/tonearm/internal/signals"
	. "codeberg.org/dergs/tonearm/pkg/schwifty/syntax"
	"codeberg.org/dergs/tonearm/pkg/tonearm"
	"codeberg.org/puregotk/puregotk/v4/gtk"
)

type TrackListRow struct {
	*gtk.Box

	columns      []Column
	dragSource   *gtk.DragSource
	sizeGroups   []*gtk.SizeGroup
	subscription *signals.Subscription
}

func (row *TrackListRow) SetDragSource(src *gtk.DragSource) {
	if row.dragSource == src {
		return
	}

	if row.dragSource != nil {
		row.RemoveController(&row.dragSource.EventController)
	}

	row.dragSource = src

	if src != nil {
		src.Ref()
		row.AddController(&src.EventController)
	}
}

func (row *TrackListRow) Setup(listItem *gtk.ListItem) {
	for i, column := range row.columns {
		column.Setup(listItem)
		row.Append(column.Widget())
		row.sizeGroups[i].AddWidget(column.Widget())
	}
}

func (row *TrackListRow) Bind(listItem *gtk.ListItem, track tonearm.Track) {
	for _, column := range row.columns {
		column.Bind(int(listItem.GetPosition()), track)
	}

	row.subscription = player.TrackChanged.On(func(t *player.TrackChangedEvent) bool {
		if t == nil {
			row.updatePlayingState(nil, nil)
			return signals.Continue
		}

		row.updatePlayingState(t.Track, track)
		return signals.Continue
	})
}

func (row *TrackListRow) Unbind() {
	for _, column := range row.columns {
		column.Unbind()
	}
	player.TrackChanged.Unsubscribe(row.subscription)
	row.subscription = nil

	row.updatePlayingState(nil, nil)
}

func (row *TrackListRow) Teardown() {
	row.SetDragSource(nil)

	for i, column := range row.columns {
		row.sizeGroups[i].RemoveWidget(column.Widget())
		row.Remove(column.Widget())
		column.Teardown()
	}
}

func (row *TrackListRow) updatePlayingState(currentTrack tonearm.Track, boundTrack tonearm.Track) {
	if boundTrack != nil && currentTrack != nil && boundTrack.ID() == currentTrack.ID() {
		row.AddCssClass("playing")
	} else {
		row.RemoveCssClass("playing")
	}
}

func NewTrackListRow(columnFuncs []ColumnFunc, sizeGroups []*gtk.SizeGroup) *TrackListRow {
	columns := make([]Column, len(columnFuncs))
	for i, constructor := range columnFuncs {
		columns[i] = constructor()
	}

	row := &TrackListRow{
		Box:        HStack()(),
		columns:    columns,
		sizeGroups: sizeGroups,
	}

	return row
}
