//go:build !windows

package windows

import (
	"errors"

	"github.com/Nigh/ahko-go/internal/launcher"
)

type InputEvent struct {
	Key        uint32
	KeyUp      bool
	Mouse      bool
	MouseX     int32
	MouseY     int32
	Modifiers  uint32
	RootWindow uintptr
}

var errUnsupported = errors.New("Windows platform feature unavailable")

func Launch(string, bool) error                        { return errUnsupported }
func Foreground() (uintptr, launcher.Rect)             { return 0, launcher.Rect{} }
func IsFullscreen(uintptr) bool                        { return false }
func IsWindowAt(uintptr, int32, int32) bool            { return false }
func StartInputHooks(func(InputEvent)) (func(), error) { return nil, errUnsupported }
func StartupStatus(string) (bool, bool, error)         { return false, false, errUnsupported }
func StartupMatches(string) (bool, error)              { return false, errUnsupported }
func SetStartup(string, bool, bool) error              { return errUnsupported }
