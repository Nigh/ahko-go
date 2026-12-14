package app

import (
	"github.com/Nigh/ahko-go/assets"
	"github.com/Nigh/ahko-go/internal/meta"
	"github.com/egoist/mygo"
)

func (a *application) createTray() {
	a.menu = mygo.NewMenu([]*mygo.MenuItem{
		{Label: meta.Name + " " + meta.Version, Disabled: true},
		mygo.Separator(),
		{Label: "Setup", Click: func(*mygo.MenuItem, *mygo.Window) { a.showSettings() }},
		{Label: "GitHub", Click: func(*mygo.MenuItem, *mygo.Window) { _ = mygo.Shell.OpenPath(meta.Repository) }},
		{Label: "Donate", Click: func(*mygo.MenuItem, *mygo.Window) { _ = mygo.Shell.OpenPath(meta.Donate) }},
		mygo.Separator(),
		{Label: "Reload", Click: func(*mygo.MenuItem, *mygo.Window) { a.reloadTray() }},
		{Label: "Exit", Click: func(*mygo.MenuItem, *mygo.Window) { a.exit() }},
	})
	tray, err := mygo.NewTray(mygo.TrayOptions{
		ID: "ahko-go", Icon: assets.IconPNG, ToolTip: meta.Name + " " + meta.Version, Menu: a.menu,
	})
	if err != nil {
		a.status.Set("System tray unavailable; right-click the gear: " + err.Error())
		return
	}
	a.tray = tray
}

func (a *application) showMoreMenu() {
	if a.menu != nil {
		a.menu.Popup(a.mainWindow)
	}
}
