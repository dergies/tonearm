package systray

import "github.com/godbus/dbus/v5"

type sniObject struct {
	server   *Server
	iconName string
}

func newSNIObject(server *Server, iconName string) *sniObject {
	return &sniObject{server: server, iconName: iconName}
}

// left-click
func (o *sniObject) Activate(x, y int32) *dbus.Error {
	if cb := o.server.onActivate; cb != nil {
		go cb()
	}
	return nil
}

// middle-click; no-op
func (o *sniObject) SecondaryActivate(x, y int32) *dbus.Error {
	return nil
}

func (o *sniObject) Scroll(delta int32, orientation string) *dbus.Error {
	return nil
}

func (o *sniObject) ContextMenu(x, y int32) *dbus.Error {
	return nil
}
