package settings

import (
	"codeberg.org/puregotk/puregotk/v4/gio"
	"codeberg.org/puregotk/puregotk/v4/gobject"
)

type GeneralSettings struct {
	settings *gio.Settings
}

const discordRPCKey = "enable-discord-rpc"

func (g *GeneralSettings) BindDiscordRPC(target *gobject.Object, property string) {
	g.settings.Bind(discordRPCKey, target, property, gio.GSettingsBindNoSensitivityValue)
}

// ConnectDiscordRPCChanged reports the initial preference and subsequent changes.
func (g *GeneralSettings) ConnectDiscordRPCChanged(cb func(bool)) {
	g.settings.ConnectChanged(new(func(_ gio.Settings, key string) {
		if key == discordRPCKey {
			cb(g.settings.GetBoolean(key))
		}
	}))
	cb(g.settings.GetBoolean(discordRPCKey))
}

func (g *GeneralSettings) BindRunInBackground(target *gobject.Object, property string) {
	g.settings.Bind("allow-running-in-background", target, property, gio.GSettingsBindNoSensitivityValue)
}

func (g *GeneralSettings) BindDefaultPage(target *gobject.Object, property string) {
	g.settings.Bind("default-page", target, property, gio.GSettingsBindNoSensitivityValue)
}

func (g *GeneralSettings) BindShowSystrayIcon(target *gobject.Object, property string) {
	g.settings.Bind("show-systray-icon", target, property, gio.GSettingsBindNoSensitivityValue)
}

func (g *GeneralSettings) BindSystraySymbolicIcon(target *gobject.Object, property string) {
	g.settings.Bind("systray-symbolic-icon", target, property, gio.GSettingsBindNoSensitivityValue)
}

func (g *GeneralSettings) ShouldHideSecretServiceWarning() bool {
	return g.settings.GetBoolean("hide-secret-service-warning")
}

func (g *GeneralSettings) ShouldRunInBackground() bool {
	return g.settings.GetBoolean("allow-running-in-background")
}

func (g *GeneralSettings) ShowSystrayIcon() bool {
	return g.settings.GetBoolean("show-systray-icon")
}

func (g *GeneralSettings) SystraySymbolicIcon() bool {
	return g.settings.GetBoolean("systray-symbolic-icon")
}

func (g *GeneralSettings) DefaultPage() string {
	return g.settings.GetString("default-page")
}

func (g *GeneralSettings) GetWindowHeight() int32 {
	return g.settings.GetInt("window-height")
}

func (g *GeneralSettings) GetWindowWidth() int32 {
	return g.settings.GetInt("window-width")
}

func (g *GeneralSettings) SetDefaultPage(path string) {
	g.settings.SetString("default-page", path)
}

func (g *GeneralSettings) SetHideSecretServiceWarning(hide bool) bool {
	return g.settings.SetBoolean("hide-secret-service-warning", hide)
}

func (g *GeneralSettings) SetWindowHeight(height int32) {
	g.settings.SetInt("window-height", height)
}

func (g *GeneralSettings) SetWindowWidth(width int32) {
	g.settings.SetInt("window-width", width)
}
