//go:build windows && (amd64 || arm64)

package windows

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestFileIconExtractsHighResolutionImageWithoutMyGoApp(t *testing.T) {
	path := filepath.Join(os.Getenv("SystemRoot"), "System32", "cmd.exe")
	data, err := FileIcon(path, 64)
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if got := img.Bounds().Size(); got.X != 64 || got.Y != 64 {
		t.Fatalf("icon bounds = %v, want 64x64", got)
	}
	visible := false
	for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y && !visible; y++ {
		for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
			if _, _, _, alpha := img.At(x, y).RGBA(); alpha != 0 {
				visible = true
				break
			}
		}
	}
	if !visible {
		t.Fatal("icon is fully transparent")
	}
}
func BenchmarkFileIcon(b *testing.B) {
	path := filepath.Join(os.Getenv("SystemRoot"), "System32", "cmd.exe")
	b.ReportAllocs()
	for range b.N {
		if _, err := FileIcon(path, 48); err != nil {
			b.Fatal(err)
		}
	}
}
