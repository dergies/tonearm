package tracklist

import (
	"slices"

	. "codeberg.org/dergs/tonearm/pkg/schwifty/syntax"
	"codeberg.org/dergs/tonearm/pkg/tonearm"
	"codeberg.org/puregotk/puregotk/v4/gdk"
	"codeberg.org/puregotk/puregotk/v4/gobject"
	"codeberg.org/puregotk/puregotk/v4/gtk"
)

type tracklistDragContext struct {
	trackBeingMoved tonearm.Track
	sourceIndex     int
	targetIndex     int
	callback        func(sourceIndex, targetIndex int, track tonearm.Track)

	dropTarget *gtk.DropTargetAsync
	listView   *gtk.ListView
}

func (ctx *tracklistDragContext) Reset() {
	ctx.sourceIndex = -1
	ctx.targetIndex = -1
	ctx.trackBeingMoved = nil
}

func (t *TrackList) SetReorderCallback(cb func(sourceIndex, targetIndex int, track tonearm.Track)) {
	t.dragContext.callback = cb

	switch {
	case cb != nil && t.dragContext.dropTarget == nil:
		t.dragContext.dropTarget = t.newDropTarget()
		t.dragContext.listView.AddController(&t.dragContext.dropTarget.EventController)

		for ptr, row := range t.factoryContext.rows {
			item := gtk.ListItemNewFromInternalPtr(ptr)
			row.SetDragSource(t.newDragSource(&row.Widget, item))
		}

	case cb == nil && t.dragContext.dropTarget != nil:
		t.dragContext.listView.RemoveController(&t.dragContext.dropTarget.EventController)
		t.dragContext.dropTarget = nil

		for _, row := range t.factoryContext.rows {
			row.SetDragSource(nil)
		}
	}
}

func (t *TrackList) newDragSource(row *gtk.Widget, listItem *gtk.ListItem) *gtk.DragSource {
	return DragSource().
		Actions(gdk.ActionMoveValue).
		ConnectPrepare(func(dragSource gtk.DragSource, x, y float64) gdk.ContentProvider {
			pos := listItem.GetPosition()
			t.dragContext.sourceIndex = int(pos)
			t.dragContext.targetIndex = int(pos)
			t.dragContext.trackBeingMoved = t.trackList[pos]

			return *gdk.NewContentProviderTyped(gobject.TypeUintVal, pos)
		}).
		ConnectDragBegin(func(dragSource gtk.DragSource, drag gdk.Drag) {
			drag.SetData("tonearm-tracklist", t.dragContext.listView.Ptr)

			preview := gtk.NewWidgetPaintable(row)
			defer preview.Unref()

			icon := preview.GetCurrentImage()
			defer gobject.ObjectNewFromInternalPtr(icon.Ptr).Unref()

			dragSource.SetIcon(icon, icon.GetIntrinsicWidth()/2, icon.GetIntrinsicHeight()/2)
		}).
		ConnectDragCancel(func(dragSource gtk.DragSource, drag gdk.Drag, reason gdk.DragCancelReason) bool {
			t.moveDraggedTrack(t.dragContext.sourceIndex)
			t.dragContext.Reset()
			return true
		})()
}

func (t *TrackList) newDropTarget() *gtk.DropTargetAsync {
	return DropTargetAsync(gdk.NewContentFormatsForGtype(gobject.TypePointerVal), gdk.ActionMoveValue).
		ConnectAccept(func(dropTarget gtk.DropTargetAsync, drop gdk.Drop) bool {
			drag := drop.GetDrag()
			if drag == nil {
				return false
			}
			defer drag.Unref()

			return drag.GetData("tonearm-tracklist") == t.dragContext.listView.Ptr
		}).
		ConnectDragMotion(func(dropTarget gtk.DropTargetAsync, drop gdk.Drop, x, y float64) gdk.DragAction {
			first := t.dragContext.listView.GetFirstChild()
			if first == nil {
				return gdk.ActionNoneValue
			}
			defer first.Unref()

			height := first.GetAllocatedHeight()
			if height <= 0 || y < 0 {
				return gdk.ActionNoneValue
			}

			i := int(y / float64(height))
			if !t.moveDraggedTrack(i) {
				return gdk.ActionNoneValue
			}

			return gdk.ActionMoveValue
		}).
		ConnectDrop(func(dropTarget gtk.DropTargetAsync, drop gdk.Drop, x, y float64) bool {
			// Guard against cancelled and unchanged moves
			from, to, track := t.dragContext.sourceIndex, t.dragContext.targetIndex, t.dragContext.trackBeingMoved
			if from < 0 {
				return false
			}

			t.dragContext.Reset()
			if from != to {
				t.dragContext.callback(from, to, track)
			}

			drop.Finish(gdk.ActionMoveValue)
			return true
		})()
}

func (t *TrackList) moveDraggedTrack(to int) bool {
	from := t.dragContext.targetIndex
	if from < 0 || from >= len(t.trackList) || to < 0 || to >= len(t.trackList) {
		return false
	}
	if from == to {
		return true
	}

	item := t.store.GetObject(uint32(from))
	defer item.Unref()

	t.trackList = slices.Delete(t.trackList, from, from+1)
	t.store.Remove(uint32(from))

	t.trackList = slices.Insert(t.trackList, to, t.dragContext.trackBeingMoved)
	t.store.Insert(uint32(to), item)
	t.dragContext.targetIndex = to

	return true
}
