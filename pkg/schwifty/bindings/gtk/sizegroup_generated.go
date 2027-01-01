package gtk

import (
	"codeberg.org/dergs/tonearm/pkg/schwifty/callback"
	"codeberg.org/puregotk/puregotk/v4/gtk"
)


type SizeGroup func() *gtk.SizeGroup

func (f SizeGroup) ConnectConstruct(cb func(*gtk.SizeGroup)) SizeGroup {
	return func() *gtk.SizeGroup {
		widget := f()
		cb(widget)
		return widget
	}
}

func (f SizeGroup) ConnectDestroy(cb func(gtk.Widget)) SizeGroup {
	return func() *gtk.SizeGroup {
		widget := f()
		callback.HandleCallback(widget.Object, "destroy", cb)
		return widget
	}
}

func (f SizeGroup) ConnectHide(cb func(gtk.Widget)) SizeGroup {
	return func() *gtk.SizeGroup {
		widget := f()
		callback.HandleCallback(widget.Object, "hide", cb)
		return widget
	}
}

func (f SizeGroup) ConnectMap(cb func(gtk.Widget)) SizeGroup {
	return func() *gtk.SizeGroup {
		widget := f()
		callback.HandleCallback(widget.Object, "map", cb)
		return widget
	}
}

func (f SizeGroup) ConnectRealize(cb func(gtk.Widget)) SizeGroup {
	return func() *gtk.SizeGroup {
		widget := f()
		callback.HandleCallback(widget.Object, "realize", cb)
		return widget
	}
}

func (f SizeGroup) ConnectShow(cb func(gtk.Widget)) SizeGroup {
	return func() *gtk.SizeGroup {
		widget := f()
		callback.HandleCallback(widget.Object, "show", cb)
		return widget
	}
}

func (f SizeGroup) ConnectUnmap(cb func(gtk.Widget)) SizeGroup {
	return func() *gtk.SizeGroup {
		widget := f()
		callback.HandleCallback(widget.Object, "unmap", cb)
		return widget
	}
}

func (f SizeGroup) ConnectUnrealize(cb func(gtk.Widget)) SizeGroup {
	return func() *gtk.SizeGroup {
		widget := f()
		callback.HandleCallback(widget.Object, "unrealize", cb)
		return widget
	}
}
