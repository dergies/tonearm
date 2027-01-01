package helpers

import (
	"context"
	"io"
	"net/http"
	"time"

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

func RenderCover(cover tonearm.Cover, target *state.State[schwifty.Paintable], staticOnly bool) context.CancelFunc {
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

		if !cover.HasAnimated() || ctx.Err() != nil || staticOnly {
			return
		}

		stream := openAnimatedCover(ctx, cover.Animated())
		if stream == nil {
			return
		}

		schwifty.OnMainThreadOncePure(func() {
			defer stream.Unref()
			if ctx.Err() != nil {
				return
			}

			media := gtk.NewMediaFile()
			gobject.SignalConnect(media.Ptr, "notify::prepared", coverNotifyHandler)

			var handlerID int
			handlerID = callback.HandleCallback(media.Object, "notify::prepared", func(mediaPtr, _ uintptr) {
				media := gtk.MediaFileNewFromInternalPtr(mediaPtr)
				callback.DeleteCallback(media.Object, "notify::prepared", handlerID)
				tracking.SetFinalizer("MediaFile", media)
				// GTK also reports failed streams as prepared. Keep the static cover in that case.
				if media.GetError() == nil && media.HasVideo() {
					setCover(media)
				}
			})

			media.SetInputStream(stream)
			media.SetLoop(true)
			media.SetMuted(true)
			media.Play()
		})
	}()

	return cancel
}

func openAnimatedCover(ctx context.Context, url string) *gio.InputStream {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil
	}
	if req.URL.Scheme == "file" {
		file := gio.FileNewForUri(url)
		defer gobject.ObjectNewFromInternalPtr(file.Ptr).Unref()
		stream, err := file.Read(nil)
		if err != nil {
			return nil
		}
		return &stream.InputStream
	}

	// GIO cannot open HTTP URLs in Flatpak.
	// So we download the file for it and just hand over the bytes.
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil
	}

	const maxSize = 16 << 20
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxSize+1))
	if err != nil || len(data) == 0 || len(data) > maxSize {
		return nil
	}

	bytes := glib.NewBytes(data, uint(len(data)))
	defer bytes.Unref()
	return &gio.NewMemoryInputStreamFromBytes(bytes).InputStream
}
