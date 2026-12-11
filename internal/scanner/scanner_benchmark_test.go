package scanner

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func BenchmarkScan(b *testing.B) {
	root := b.TempDir()
	for i := 0; i < 8; i++ {
		if err := os.WriteFile(filepath.Join(root, fmt.Sprintf("Item%02d.exe", i)), nil, 0600); err != nil {
			b.Fatal(err)
		}
	}
	for group := 0; group < 2; group++ {
		dir := filepath.Join(root, fmt.Sprintf("Group%02d", group))
		if err := os.Mkdir(dir, 0700); err != nil {
			b.Fatal(err)
		}
		for i := 0; i < MaxItems; i++ {
			path := filepath.Join(dir, fmt.Sprintf("Item%02d.exe", i))
			if err := os.WriteFile(path, nil, 0600); err != nil {
				b.Fatal(err)
			}
		}
	}
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		if _, err := Scan(root); err != nil {
			b.Fatal(err)
		}
	}
}
