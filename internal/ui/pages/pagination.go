package pages

import (
	"log/slog"

	"codeberg.org/dergs/tonearm/internal/signals"
	"codeberg.org/dergs/tonearm/pkg/schwifty"
	"codeberg.org/dergs/tonearm/pkg/schwifty/callback"
	"codeberg.org/dergs/tonearm/pkg/schwifty/syntax"
	"codeberg.org/dergs/tonearm/pkg/schwifty/utils/weak"
	"codeberg.org/puregotk/puregotk/v4/gdk"
	"codeberg.org/puregotk/puregotk/v4/gobject"
	"codeberg.org/puregotk/puregotk/v4/gtk"
)

// Reuse one native callback across pages. PureGo retains native callbacks even
// after their signal handlers have been disconnected.
var onAfterPaint = func(clock gdk.FrameClock) {
	callback.CallbackHandler[any](clock.Object, "after-paint", clock)
}

func afterPaint(widget *gtk.Widget, cb func()) (cancel func()) {
	clock := widget.GetFrameClock()
	if clock == nil {
		return nil
	}

	signalID := clock.ConnectAfterPaint(&onAfterPaint)
	var id int
	cancel = func() {
		gobject.SignalHandlerDisconnect(&clock.Object, signalID)
		callback.DeleteCallback(clock.Object, "after-paint", id)
		clock.Unref()
	}
	id = callback.HandleCallback(clock.Object, "after-paint", func(gdk.FrameClock) {
		cancel()
		cb()
	})
	clock.RequestPhase(gdk.FrameClockPhaseAfterPaintValue)
	return cancel
}

func paginatedWindow[T any](child schwifty.BaseWidgetable, consumed func() bool, next func() ([]T, error), appendItems func([]T)) schwifty.ScrolledWindow {
	var ref weak.ObjectRef
	var loading bool
	var cancelCheck func()
	var loadMore func() bool

	// If the new content still fits, GTK may leave the adjustment unchanged.
	// Check after layout even when no adjustment signal was emitted.
	checkSize := func() {
		cancelCheck = nil
		ref.Use(func(obj *gobject.Object) {
			sw := gtk.ScrolledWindowNewFromInternalPtr(obj.Ptr)
			if !sw.GetMapped() {
				return
			}
			adj := sw.GetVadjustment()
			defer adj.Unref()
			if adj.GetPageSize() > 0 && adj.GetUpper() <= adj.GetPageSize() {
				loadMore()
			}
		})
	}

	loadMore = func() bool {
		if loading || cancelCheck != nil {
			return signals.Continue
		}
		if consumed() {
			return signals.Unsubscribe
		}
		loading = true
		go func() {
			items, err := next()
			schwifty.OnMainThreadOncePure(func() {
				if err != nil {
					loading = false
					slog.Warn("Could not load next page", "error", err)
					return
				}
				// A cached page can be unrealized during a fetch. Append its
				// results even then, since the paginator already advanced.
				ref.Use(func(obj *gobject.Object) {
					widget := gtk.WidgetNewFromInternalPtr(obj.Ptr)
					appendItems(items)
					loading = false
					if widget.GetMapped() && !consumed() {
						cancelCheck = afterPaint(widget, checkSize)
					}
				})
			})
		}()
		return signals.Continue
	}

	return syntax.ScrolledWindow().
		Child(child).
		Policy(gtk.PolicyNeverValue, gtk.PolicyAutomaticValue).
		ConnectConstruct(func(sw *gtk.ScrolledWindow) {
			ref = weak.NewObjectRef(sw)
		}).
		ConnectMap(func(widget gtk.Widget) {
			if !loading && !consumed() {
				cancelCheck = afterPaint(&widget, checkSize)
			}
		}).
		ConnectUnmap(func(gtk.Widget) {
			if cancelCheck != nil {
				cancelCheck()
				cancelCheck = nil
			}
		}).
		ConnectReachEdgeSoon(gtk.PosBottomValue, loadMore)
}
