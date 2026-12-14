package platform

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/Nigh/ahko-go/internal/scanner"
)

func Launch(path string, privilege scanner.Privilege) error {
	if privilege == scanner.Admin {
		return errors.New("administrator shortcuts are unavailable on Linux")
	}
	path, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if info.Mode().IsRegular() && info.Mode().Perm()&0111 != 0 {
		if filepath.Ext(path) == ".desktop" {
			return exec.Command("gio", "launch", path).Run()
		}
		cmd := exec.Command(path)
		cmd.Dir = filepath.Dir(path)
		if err := cmd.Start(); err != nil {
			return err
		}
		go cmd.Wait()
		return nil
	}
	return exec.Command("gio", "open", path).Run()
}
