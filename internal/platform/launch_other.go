//go:build !linux

package platform

import (
	"github.com/Nigh/ahko-go/internal/platform/windows"
	"github.com/Nigh/ahko-go/internal/scanner"
)

func Launch(path string, privilege scanner.Privilege) error {
	return windows.Launch(path, privilege)
}
