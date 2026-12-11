//go:build windows

package windows

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestWorkingDirectory(t *testing.T) {
	for _, tc := range []struct {
		path, want string
	}{
		{`C:\Program Files\Shortcuts\Tool.LNK`, ""},
		{`C:\Program Files\Apps\tool.exe`, `C:\Program Files\Apps`},
	} {
		if got := workingDirectory(tc.path); got != tc.want {
			t.Errorf("workingDirectory(%q) = %q, want %q", tc.path, got, tc.want)
		}
	}
}

func TestLaunchShortcutWorkingDirectory(t *testing.T) {
	root := t.TempDir()
	workdir := filepath.Join(root, "start here")
	if err := os.Mkdir(workdir, 0755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "target.lnk")
	marker := filepath.Join(root, "working-directory.txt")
	script := `$w = New-Object -ComObject WScript.Shell; $l = $w.CreateShortcut($env:AHKO_TEST_LINK); $l.TargetPath = Join-Path $env:SystemRoot 'System32\cmd.exe'; $l.Arguments = '/d /c cd > "' + $env:AHKO_TEST_MARKER + '"'; $l.WorkingDirectory = $env:AHKO_TEST_WORKDIR; $l.WindowStyle = 7; $l.Save()`
	create := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script)
	create.Env = append(os.Environ(),
		"AHKO_TEST_LINK="+link,
		"AHKO_TEST_MARKER="+marker,
		"AHKO_TEST_WORKDIR="+workdir,
	)
	if output, err := create.CombinedOutput(); err != nil {
		t.Fatalf("create shortcut: %v: %s", err, output)
	}
	if err := Launch(link, false); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		data, err := os.ReadFile(marker)
		if err == nil {
			if got := strings.TrimSpace(string(data)); !strings.EqualFold(filepath.Clean(got), filepath.Clean(workdir)) {
				t.Fatalf("shortcut working directory = %q, want %q", got, workdir)
			}
			return
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatal("shortcut did not write working-directory marker")
}
