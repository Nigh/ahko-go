//go:build !windows

package update

import (
	"errors"
	"fmt"
	"os"
)

var errUpdatePlatform = errors.New("self-update is supported only on Windows")

func ScheduleReplacement(string, string) error      { return errUpdatePlatform }
func ApplyReplacement(string, string, string) error { return errUpdatePlatform }
func SetConfirmationToken(string) error             { return errUpdatePlatform }
func ConfirmationToken() string                     { return "" }
func ConfirmReplacement(string) error               { return errUpdatePlatform }
func ShowUpdateError(message string)                { fmt.Fprintln(os.Stderr, message) }
