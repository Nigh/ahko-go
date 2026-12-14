package main

import (
	"fmt"
	"os"

	"github.com/Nigh/ahko-go/internal/app"
	"github.com/Nigh/ahko-go/internal/meta"
	"github.com/Nigh/ahko-go/internal/platform/windows"
	"github.com/Nigh/ahko-go/internal/update"
	"github.com/egoist/mygo"
)

// Helpers exit before startup. Login and update restarts must retain their
// inherited token; relaunching would also invalidate the updater's process handle.
func shouldRequestElevation(args []string) bool {
	if len(args) > 0 {
		switch args[0] {
		case windows.StartupTaskMarker, "--confirm-update", "--restart-after-update":
			return false
		}
	}
	return true
}

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "--configure-startup":
			if len(os.Args) != 4 || windows.ConfigureStartup(os.Args[2], os.Args[3]) != nil {
				os.Exit(1)
			}
			return
		case "--open-standard":
			if len(os.Args) != 3 {
				os.Exit(1)
			}
			os.Exit(windows.OpenStandard(os.Args[2]))
		case "--apply-update":
			if len(os.Args) != 5 {
				update.ShowUpdateError("invalid update helper arguments")
				os.Exit(1)
			}
			if err := update.ApplyReplacement(os.Args[2], os.Args[3], os.Args[4]); err != nil {
				os.Exit(1)
			}
			return
		case "--confirm-update":
			if len(os.Args) != 3 {
				update.ShowUpdateError("invalid update confirmation arguments")
				os.Exit(1)
			}
			if err := update.SetConfirmationToken(os.Args[2]); err != nil {
				update.ShowUpdateError(err.Error())
				os.Exit(1)
			}
		}
	}
	if shouldRequestElevation(os.Args[1:]) {
		relaunched, err := windows.RequestElevation()
		if err != nil {
			update.ShowUpdateError(fmt.Sprintf("Could not request administrator privileges: %v", err))
			os.Exit(1)
		}
		if relaunched {
			return
		}
	}
	mygo.App.SetName(meta.Name)
	mygo.App.SetVersion(meta.Version)
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}
	if err := app.Run(); err != nil {
		update.ShowUpdateError(fmt.Sprintf("%s %s: %v", meta.Name, meta.Version, err))
		os.Exit(1)
	}
}
