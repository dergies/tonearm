package systray

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/godbus/dbus/v5"
	"github.com/godbus/dbus/v5/prop"
)

const (
	sniInterface   = "org.kde.StatusNotifierItem"
	sniPath        = dbus.ObjectPath("/StatusNotifierItem")
	watcherService = "org.kde.StatusNotifierWatcher"
	watcherPath    = dbus.ObjectPath("/StatusNotifierWatcher")
	watcherIface   = "org.kde.StatusNotifierWatcher"
	menuPath       = dbus.ObjectPath("/StatusNotifierMenu")
	menuIface      = "com.canonical.dbusmenu"
)

var log = slog.With("module", "systray")

type Pixmap struct {
	Width  int32
	Height int32
	Data   []byte
}

type ToolTip struct {
	IconName    string
	IconData    []Pixmap
	Title       string
	Description string
}

type Server struct {
	conn       *dbus.Conn
	sniName    string
	id         string
	title      string
	sniObj     *sniObject
	menuObj    *menuObject
	onActivate func()
	onQuit     func()
}

type Config struct {
	ID       string
	Title    string
	IconName string
}

func NewServer(config Config) (*Server, error) {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return nil, fmt.Errorf("failed to connect to session D-Bus: %w", err)
	}

	pid := os.Getpid()
	name := fmt.Sprintf("org.kde.StatusNotifierItem-%d-1", pid)

	s := &Server{
		conn:    conn,
		sniName: name,
		id:      config.ID,
		title:   config.Title,
	}
	s.menuObj = newMenuObject(s)
	s.sniObj = newSNIObject(s, config.IconName)
	return s, nil
}

func (s *Server) OnActivate(cb func()) { s.onActivate = cb }

func (s *Server) OnQuit(cb func()) { s.onQuit = cb }

func (s *Server) Register() error {
	if err := s.conn.Export(s.menuObj, menuPath, menuIface); err != nil {
		return fmt.Errorf("failed to export dbusmenu object: %w", err)
	}

	if err := s.conn.Export(s.sniObj, sniPath, sniInterface); err != nil {
		return fmt.Errorf("failed to export SNI methods: %w", err)
	}

	if _, err := prop.Export(s.conn, sniPath, prop.Map{
		sniInterface: {
			"Category":            {Value: "ApplicationStatus", Writable: false, Emit: prop.EmitFalse},
			"Id":                  {Value: s.id, Writable: false, Emit: prop.EmitFalse},
			"Title":               {Value: s.title, Writable: false, Emit: prop.EmitFalse},
			"Status":              {Value: "Active", Writable: false, Emit: prop.EmitTrue},
			"WindowId":            {Value: uint32(0), Writable: false, Emit: prop.EmitFalse},
			"IconName":            {Value: s.sniObj.iconName, Writable: false, Emit: prop.EmitFalse},
			"IconPixmap":          {Value: []Pixmap{}, Writable: false, Emit: prop.EmitFalse},
			"OverlayIconName":     {Value: "", Writable: false, Emit: prop.EmitFalse},
			"OverlayIconPixmap":   {Value: []Pixmap{}, Writable: false, Emit: prop.EmitFalse},
			"AttentionIconName":   {Value: "", Writable: false, Emit: prop.EmitFalse},
			"AttentionIconPixmap": {Value: []Pixmap{}, Writable: false, Emit: prop.EmitFalse},
			"AttentionMovieName":  {Value: "", Writable: false, Emit: prop.EmitFalse},
			"ToolTip":             {Value: ToolTip{IconName: "", IconData: []Pixmap{}, Title: s.title, Description: ""}, Writable: false, Emit: prop.EmitFalse},
			"ItemIsMenu":          {Value: false, Writable: false, Emit: prop.EmitFalse},
			"Menu":                {Value: menuPath, Writable: false, Emit: prop.EmitFalse},
		},
	}); err != nil {
		return fmt.Errorf("failed to export SNI properties: %w", err)
	}

	if _, err := prop.Export(s.conn, menuPath, prop.Map{
		menuIface: {
			"Version":       {Value: uint32(4), Writable: false, Emit: prop.EmitFalse},
			"TextDirection": {Value: "ltr", Writable: false, Emit: prop.EmitFalse},
			"Status":        {Value: "normal", Writable: false, Emit: prop.EmitFalse},
			"IconThemePath": {Value: []string{}, Writable: false, Emit: prop.EmitFalse},
		},
	}); err != nil {
		return fmt.Errorf("failed to export dbusmenu properties: %w", err)
	}

	reply, err := s.conn.RequestName(s.sniName, dbus.NameFlagDoNotQueue)
	if err != nil {
		return fmt.Errorf("failed to request D-Bus name %s: %w", s.sniName, err)
	}
	if reply != dbus.RequestNameReplyPrimaryOwner {
		return fmt.Errorf("D-Bus name %s is already taken", s.sniName)
	}

	watcher := s.conn.Object(watcherService, watcherPath)
	if call := watcher.Call(watcherIface+".RegisterStatusNotifierItem", 0, s.sniName); call.Err != nil {
		log.Warn("could not register with StatusNotifierWatcher; systray icon may not appear",
			"error", call.Err)
	}

	return nil
}

func (s *Server) Unregister() {
	if _, err := s.conn.ReleaseName(s.sniName); err != nil {
		log.Warn("error releasing D-Bus name", "name", s.sniName, "error", err)
	}
	if err := s.conn.Close(); err != nil {
		log.Warn("error closing D-Bus connection", "error", err)
	}
}
