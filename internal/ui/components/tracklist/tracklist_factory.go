package tracklist

import (
	"codeberg.org/dergs/tonearm/internal/gettext"
	"codeberg.org/puregotk/puregotk/v4/gtk"
)

type tracklistFactoryContext struct {
	columnFuncs      []ColumnFunc
	columnSizeGroups []*gtk.SizeGroup
	rows             map[uintptr]*TrackListRow
}

func (t *TrackList) onBind(_ gtk.SignalListItemFactory, listItem *gtk.ListItem) {
	row, ok := t.factoryContext.rows[listItem.Ptr]
	if !ok {
		logger.Error("failed to bind, could not find matching row for list item")
		return
	}

	track := t.trackList[listItem.GetPosition()]
	row.Bind(listItem, track)

	isStreamable := track.IsStreamable()
	listItem.SetActivatable(isStreamable)
	row.SetSensitive(isStreamable)
	if !isStreamable {
		row.SetTooltipText(gettext.Get("This track is not available for streaming"))
	} else {
		row.SetTooltipText("")
	}
}

func (t *TrackList) onUnbind(_ gtk.SignalListItemFactory, listItem *gtk.ListItem) {
	row, ok := t.factoryContext.rows[listItem.Ptr]
	if !ok {
		logger.Error("failed to unbind, could not find matching row for list item")
		return
	}
	row.Unbind()
}

func (t *TrackList) onSetup(_ gtk.SignalListItemFactory, listItem *gtk.ListItem) {
	row := NewTrackListRow(t.factoryContext.columnFuncs, t.factoryContext.columnSizeGroups)
	row.Setup(listItem)
	t.factoryContext.rows[listItem.Ptr] = row

	if t.dragContext.callback != nil {
		row.SetDragSource(t.newDragSource(&row.Widget, listItem))
	}

	listItem.SetChild(&row.Widget)
}

func (t *TrackList) onTeardown(_ gtk.SignalListItemFactory, listItem *gtk.ListItem) {
	row, ok := t.factoryContext.rows[listItem.Ptr]
	if !ok {
		logger.Error("failed to teardown, could not find matching row for list item")
		return
	}
	row.Teardown()
	delete(t.factoryContext.rows, listItem.Ptr)
}
