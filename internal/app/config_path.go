package app

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
)

func resolveConfigPath() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	portable := filepath.Join(filepath.Dir(exe), "setting.ini")
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	fallback := filepath.Join(base, "ahko-go", "setting.ini")
	if runtime.GOOS == "linux" {
		return fallback, nil
	}
	if _, err := os.Stat(fallback); err == nil {
		return fallback, nil
	} else if !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}
	if writableDirectory(filepath.Dir(portable)) && writableConfigFile(portable) {
		return portable, nil
	}
	if err := os.MkdirAll(filepath.Dir(fallback), 0700); err != nil {
		return "", err
	}
	if err := copyExistingConfig(portable, fallback); err != nil {
		return "", err
	}
	return fallback, nil
}

func writableDirectory(dir string) bool {
	f, err := os.CreateTemp(dir, ".ahko-write-*")
	if err != nil {
		return false
	}
	name := f.Name()
	if err := f.Close(); err != nil {
		_ = os.Remove(name)
		return false
	}
	return os.Remove(name) == nil
}

func writableConfigFile(path string) bool {
	f, err := os.OpenFile(path, os.O_WRONLY, 0)
	if err == nil {
		return f.Close() == nil
	}
	return errors.Is(err, fs.ErrNotExist)
}

func copyExistingConfig(src, dst string) error {
	if _, err := os.Stat(dst); err == nil {
		return nil
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	in, err := os.Open(src)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer in.Close()
	tmp, err := os.CreateTemp(filepath.Dir(dst), ".setting-*.tmp")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if _, err := io.Copy(tmp, in); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Link(name, dst)
}
