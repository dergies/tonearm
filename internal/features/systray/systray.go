//go:build linux

package systray

import (
	"log/slog"
	"os"
	"sync"

	"codeberg.org/dergs/tonearm/internal/gettext"
	"codeberg.org/dergs/tonearm/internal/settings"
	"codeberg.org/dergs/tonearm/pkg/schwifty"
	"codeberg.org/dergs/tonearm/pkg/systray"
	"codeberg.org/puregotk/puregotk/v4/adw"
	"codeberg.org/puregotk/puregotk/v4/gio"
	"github.com/infinytum/injector"
)

var (
	server   *systray.Server
	serverMu sync.Mutex

	// currentIconName tracks the icon the running server was created with,
	// so we can detect when the symbolic/colored preference changes.
	currentIconName string

	// gs is kept alive at package scope so it is not garbage-collected.
	gs              *gio.Settings
	changedCallback = func(_ gio.Settings, _ string) {
		go updateSystray()
	}
)

const (
	Supported = true

	iconNameColored  = "dev.dergs.Tonearm"
	iconNameSymbolic = "dev.dergs.Tonearm-symbolic"
)

func systrayIconName() string {
	if settings.General().SystraySymbolicIcon() {
		return iconNameSymbolic
	}
	return iconNameColored
}

func updateSystray() {
	serverMu.Lock()
	defer serverMu.Unlock()

	shouldShow := settings.General().ShouldRunInBackground() && settings.General().ShowSystrayIcon()
	iconName := systrayIconName()

	// If the icon preference changed while the tray is up, tear down the
	// existing server so it gets recreated below with the new icon.
	if shouldShow && server != nil && iconName != currentIconName {
		server.Unregister()
		server = nil
	}

	if shouldShow && server == nil {
		var err error
		server, err = systray.NewServer(systray.Config{
			ID:        "dev.dergs.Tonearm",
			Title:     "Tonearm",
			IconName:  iconName,
			OpenLabel: gettext.Get("Open Tonearm"),
			QuitLabel: gettext.Get("Quit"),
		})
		if err != nil {
			slog.Error("failed to create systray server", "error", err, "module", "systray")
			return
		}

		server.OnActivate(func() {
			schwifty.OnMainThreadOncePure(func() {
				window := injector.MustInject[*adw.ApplicationWindow]()
				window.Show()
				window.Present()
			})
		})

		server.OnQuit(func() {
			schwifty.OnMainThreadOncePure(func() {
				window := injector.MustInject[*adw.ApplicationWindow]()
				window.GetApplication().Quit()
				os.Exit(0)
			})
		})

		if err := server.Register(); err != nil {
			slog.Error("failed to register systray server", "error", err, "module", "systray")
			server.Unregister()
			server = nil
			return
		}
		currentIconName = iconName
	} else if !shouldShow && server != nil {
		server.Unregister()
		server = nil
		currentIconName = ""
	}
}

func init() {
	gs = gio.NewSettings("dev.dergs.Tonearm")
	gs.ConnectChanged(&changedCallback)
	// Read the watched keys once so GLib starts monitoring them for changes.
	gs.GetBoolean("show-systray-icon")
	gs.GetBoolean("allow-running-in-background")
	gs.GetBoolean("systray-symbolic-icon")

	go updateSystray()
}
