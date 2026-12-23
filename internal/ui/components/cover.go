package components

import (
	"context"

	"codeberg.org/dergs/tonearm/internal/resources"
	"codeberg.org/dergs/tonearm/pkg/schwifty"
	"codeberg.org/dergs/tonearm/pkg/schwifty/callback"
	"codeberg.org/dergs/tonearm/pkg/schwifty/state"
	"codeberg.org/dergs/tonearm/pkg/schwifty/tracking"
	"codeberg.org/dergs/tonearm/pkg/tonearm"
	"codeberg.org/dergs/tonearm/pkg/utils/imgutil"
	"codeberg.org/puregotk/puregotk/v4/gio"
	"codeberg.org/puregotk/puregotk/v4/glib"
	"codeberg.org/puregotk/puregotk/v4/gobject"
	"codeberg.org/puregotk/puregotk/v4/gtk"
	"github.com/infinytum/injector"
)

var coverNotifyHandler = glib.NewCallback(new(func(mediaPtr uintptr, arg2 uintptr) {
	callback.CallbackHandler[any](gtk.MediaFileNewFromInternalPtr(mediaPtr).Object, "notify::prepared", mediaPtr, arg2)
}))

func RenderCover(cover tonearm.Cover, target *state.State[schwifty.Paintable]) context.CancelFunc {
	ctx, cancel := context.WithCancel(context.Background())
	setCover := func(image schwifty.Paintable) {
		schwifty.OnMainThreadOncePure(func() {
			if ctx.Err() == nil {
				target.SetValue(image)
			}
		})
	}

	if !cover.HasStatic() && !cover.HasAnimated() {
		setCover(resources.MissingAlbum())
		return cancel
	}

	go func() {
		if cover.HasStatic() {
			texture, err := injector.MustInject[*imgutil.ImgUtil]().FetchCropped(cover.Static())
			if err != nil {
				setCover(resources.MissingAlbum())
				return
			}
			setCover(texture)
		}

		if !cover.HasAnimated() || ctx.Err() != nil {
			return
		}

		file := gio.FileNewForUri(cover.Animated())
		if file == nil {
			return
		}

		media := gtk.NewMediaFileForFile(file)

		gobject.SignalConnect(media.Ptr, "notify::prepared", coverNotifyHandler)

		media.SetLoop(true)
		media.SetMuted(true)
		media.Play()

		var handlerId int
		handlerId = callback.HandleCallback(media.Object, "notify::prepared", func(mediaptr uintptr, _ uintptr) {
			media := gtk.MediaFileNewFromInternalPtr(mediaptr)
			tracking.SetFinalizer("MediaFile", media)
			callback.DeleteCallback(media.Object, "notify::prepared", handlerId)
			setCover(media)
		})

	}()

	return cancel
}
