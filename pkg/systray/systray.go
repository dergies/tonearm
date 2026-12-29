package systray

import (
	"fmt"
	"log/slog"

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
	id         string
	title      string
	sniObj     *sniObject
	menuObj    *menuObject
	onActivate func()
	onQuit     func()
}

type Config struct {
	ID        string
	Title     string
	IconName  string
	OpenLabel string
	QuitLabel string
}

func NewServer(config Config) (*Server, error) {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return nil, fmt.Errorf("failed to connect to session D-Bus: %w", err)
	}

	s := &Server{
		conn:  conn,
		id:    config.ID,
		title: config.Title,
	}
	s.menuObj = newMenuObject(s, config)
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

	// Handle the case where the notifier watcher is not ready yet
	// or maybe gets restarted.
	signals := make(chan *dbus.Signal, 1)
	s.conn.Signal(signals)
	err := s.conn.AddMatchSignal(
		dbus.WithMatchSender("org.freedesktop.DBus"),
		dbus.WithMatchInterface("org.freedesktop.DBus"),
		dbus.WithMatchMember("NameOwnerChanged"),
		dbus.WithMatchArg(0, watcherService),
	)
	s.registerWithWatcher()
	if err != nil {
		s.conn.RemoveSignal(signals)
		log.Warn("could not monitor StatusNotifierWatcher", "error", err)
		return nil
	}

	// Closing the connection in Unregister closes the signal channel.
	// So we can safely let this run in a go routine unsupervised.
	go func() {
		for signal := range signals {
			// Double-check we are processing only what we expect
			if signal.Name == "org.freedesktop.DBus.NameOwnerChanged" && signal.Body[2] != "" {
				s.registerWithWatcher()
			}
		}
	}()
	return nil
}

func (s *Server) registerWithWatcher() {
	// Passing the path as a string lets the watcher use this connection's unique bus name.
	watcher := s.conn.Object(watcherService, watcherPath)
	if call := watcher.Call(watcherIface+".RegisterStatusNotifierItem", 0, string(sniPath)); call.Err != nil {
		log.Warn("could not register with StatusNotifierWatcher; systray icon may not appear",
			"error", call.Err)
	}
}

func (s *Server) Unregister() {
	if err := s.conn.Close(); err != nil {
		log.Warn("error closing D-Bus connection", "error", err)
	}
}
