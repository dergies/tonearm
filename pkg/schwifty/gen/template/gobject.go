package schwifty

import (
	"codeberg.org/dergs/tonearm/pkg/schwifty/callback"
	"codeberg.org/puregotk/puregotk/v4/gtk"
)

type TEMPLATE_BASE_TYPE struct{ gtk.Widget }

type TEMPLATE_TYPE func() TEMPLATE_BASE_TYPE

func (f TEMPLATE_TYPE) ConnectConstruct(cb func(TEMPLATE_BASE_TYPE)) TEMPLATE_TYPE {
	return func() TEMPLATE_BASE_TYPE {
		widget := f()
		cb(widget)
		return widget
	}
}

func (f TEMPLATE_TYPE) ConnectDestroy(cb func(gtk.Widget)) TEMPLATE_TYPE {
	return func() TEMPLATE_BASE_TYPE {
		widget := f()
		callback.HandleCallback(widget.Object, "destroy", cb)
		return widget
	}
}

func (f TEMPLATE_TYPE) ConnectHide(cb func(gtk.Widget)) TEMPLATE_TYPE {
	return func() TEMPLATE_BASE_TYPE {
		widget := f()
		callback.HandleCallback(widget.Object, "hide", cb)
		return widget
	}
}

func (f TEMPLATE_TYPE) ConnectMap(cb func(gtk.Widget)) TEMPLATE_TYPE {
	return func() TEMPLATE_BASE_TYPE {
		widget := f()
		callback.HandleCallback(widget.Object, "map", cb)
		return widget
	}
}

func (f TEMPLATE_TYPE) ConnectRealize(cb func(gtk.Widget)) TEMPLATE_TYPE {
	return func() TEMPLATE_BASE_TYPE {
		widget := f()
		callback.HandleCallback(widget.Object, "realize", cb)
		return widget
	}
}

func (f TEMPLATE_TYPE) ConnectShow(cb func(gtk.Widget)) TEMPLATE_TYPE {
	return func() TEMPLATE_BASE_TYPE {
		widget := f()
		callback.HandleCallback(widget.Object, "show", cb)
		return widget
	}
}

func (f TEMPLATE_TYPE) ConnectUnmap(cb func(gtk.Widget)) TEMPLATE_TYPE {
	return func() TEMPLATE_BASE_TYPE {
		widget := f()
		callback.HandleCallback(widget.Object, "unmap", cb)
		return widget
	}
}

func (f TEMPLATE_TYPE) ConnectUnrealize(cb func(gtk.Widget)) TEMPLATE_TYPE {
	return func() TEMPLATE_BASE_TYPE {
		widget := f()
		callback.HandleCallback(widget.Object, "unrealize", cb)
		return widget
	}
}
