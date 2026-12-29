package systray

import "github.com/godbus/dbus/v5"

type menuItem struct {
	ID         int32
	Properties map[string]dbus.Variant
	Children   []dbus.Variant
}

type menuEvent struct {
	ID        int32
	EventID   string
	Data      dbus.Variant
	Timestamp uint32
}

type menuItemProps struct {
	ID         int32
	Properties map[string]dbus.Variant
}

type menuObject struct {
	server    *Server
	revision  uint32
	openLabel string
	quitLabel string
}

func newMenuObject(server *Server, config Config) *menuObject {
	return &menuObject{
		server:    server,
		revision:  1,
		openLabel: config.OpenLabel,
		quitLabel: config.QuitLabel,
	}
}

func (m *menuObject) GetLayout(parentId int32, recursionDepth int32, propertyNames []string) (uint32, menuItem, *dbus.Error) {
	open := menuItem{
		ID: 1,
		Properties: map[string]dbus.Variant{
			"label":   dbus.MakeVariant(m.openLabel),
			"enabled": dbus.MakeVariant(true),
			"visible": dbus.MakeVariant(true),
		},
		Children: []dbus.Variant{},
	}

	sep := menuItem{
		ID: 2,
		Properties: map[string]dbus.Variant{
			"type":    dbus.MakeVariant("separator"),
			"visible": dbus.MakeVariant(true),
		},
		Children: []dbus.Variant{},
	}

	quit := menuItem{
		ID: 3,
		Properties: map[string]dbus.Variant{
			"label":   dbus.MakeVariant(m.quitLabel),
			"enabled": dbus.MakeVariant(true),
			"visible": dbus.MakeVariant(true),
		},
		Children: []dbus.Variant{},
	}

	root := menuItem{
		ID:         0,
		Properties: map[string]dbus.Variant{},
		Children: []dbus.Variant{
			dbus.MakeVariant(open),
			dbus.MakeVariant(sep),
			dbus.MakeVariant(quit),
		},
	}

	return m.revision, root, nil
}

func (m *menuObject) GetGroupProperties(ids []int32, propertyNames []string) ([]menuItemProps, *dbus.Error) {
	return []menuItemProps{}, nil
}

func (m *menuObject) GetProperty(id int32, name string) (dbus.Variant, *dbus.Error) {
	return dbus.MakeVariant(""), nil
}

func (m *menuObject) Event(id int32, eventId string, data dbus.Variant, timestamp uint32) *dbus.Error {
	if eventId != "clicked" {
		return nil
	}
	switch id {
	case 1: // Open
		if cb := m.server.onActivate; cb != nil {
			go cb()
		}
	case 3: // Quit
		if cb := m.server.onQuit; cb != nil {
			go cb()
		}
	}
	return nil
}

func (m *menuObject) EventGroup(events []menuEvent) ([]int32, *dbus.Error) {
	var failedIDs []int32
	for _, event := range events {
		if err := m.Event(event.ID, event.EventID, event.Data, event.Timestamp); err != nil {
			failedIDs = append(failedIDs, event.ID)
		}
	}
	return failedIDs, nil
}

func (m *menuObject) AboutToShow(id int32) (bool, *dbus.Error) {
	return false, nil
}

func (m *menuObject) AboutToShowGroup(ids []int32) ([]int32, []int32, *dbus.Error) {
	return []int32{}, []int32{}, nil
}
