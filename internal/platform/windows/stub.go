//go:build !windows

package windows

import (
	"errors"

	"github.com/Nigh/ahko-go/internal/scanner"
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

func Launch(string, scanner.Privilege) error           { return errUnsupported }
func OpenStandard(string) int                          { return 1 }
func RequestElevation() (bool, error)                  { return false, nil }
func ConfigureStartup(string, string) error            { return errUnsupported }
func Foreground() (uintptr, int64)                     { return 0, 0 }
func FileIcon(string, int) ([]byte, error)             { return nil, errUnsupported }
func IsFullscreen(uintptr) bool                        { return false }
func IsWindowAt(uintptr, int32, int32) bool            { return false }
func StartInputHooks(func(InputEvent)) (func(), error) { return nil, errUnsupported }
func StartupStatus(string) (bool, bool, error)         { return false, false, errUnsupported }
func StartupMatches(string) (bool, error)              { return false, errUnsupported }
func SetStartup(string, bool, bool) error              { return errUnsupported }
