//go:build windows

package windows

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Nigh/ahko-go/internal/scanner"
	"golang.org/x/sys/windows"
)

func TestMain(m *testing.M) {
	// The test executable takes ahko's place when testing an elevated launch.
	if len(os.Args) == 3 && os.Args[1] == "--open-standard" {
		os.Exit(OpenStandard(os.Args[2]))
	}
	if len(os.Args) == 3 && os.Args[1] == "--record-standard" {
		dir, err := os.Getwd()
		if err != nil || requireStandard(windows.GetCurrentProcessToken()) != nil || os.WriteFile(os.Args[2], []byte(dir), 0600) != nil {
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func TestPrivilegeChange(t *testing.T) {
	for _, tc := range []struct {
		requested, normal, elevated scanner.Privilege
	}{
		{scanner.Inherit, scanner.Inherit, scanner.Inherit},
		{scanner.Admin, scanner.Admin, scanner.Inherit},
		{scanner.Standard, scanner.Inherit, scanner.Standard},
	} {
		if normal, elevated := privilegeChange(tc.requested, false), privilegeChange(tc.requested, true); normal != tc.normal || elevated != tc.elevated {
			t.Errorf("requested %v: normal %v, elevated %v; want %v, %v", tc.requested, normal, elevated, tc.normal, tc.elevated)
		}
	}
}

func TestRequireStandardRejectsUnknownToken(t *testing.T) {
	if err := requireStandard(0); err == nil {
		t.Fatal("accepted an invalid token as a standard user")
	}
}

func TestStandardShortcut(t *testing.T) {
	token := windows.GetCurrentProcessToken()
	elevated, err := tokenElevated(token)
	if err != nil {
		t.Fatal(err)
	}
	if elevated {
		if code := OpenStandard(""); code != int(windows.ERROR_ACCESS_DENIED) {
			t.Fatalf("elevated helper returned %d, want access denied", code)
		}
		linked, err := token.GetLinkedToken()
		if err != nil {
			t.Skipf("no linked UAC token: %v", err)
		}
		linked.Close()
	}
	testShortcut(t, scanner.Standard)
}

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
	testShortcut(t, scanner.Inherit)
}

func testShortcut(t *testing.T, privilege scanner.Privilege) {
	t.Helper()
	root := t.TempDir()
	workdir := filepath.Join(root, "start here")
	if err := os.Mkdir(workdir, 0755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "target.lnk")
	marker := filepath.Join(root, "working-directory.txt")
	target := filepath.Join(os.Getenv("SystemRoot"), "System32", "cmd.exe")
	args := `/d /c cd > "` + marker + `"`
	if privilege == scanner.Standard {
		var err error
		target, err = os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		args = `--record-standard "` + marker + `"`
	}
	script := `$w = New-Object -ComObject WScript.Shell; $l = $w.CreateShortcut($env:AHKO_TEST_LINK); $l.TargetPath = $env:AHKO_TEST_TARGET; $l.Arguments = $env:AHKO_TEST_ARGS; $l.WorkingDirectory = $env:AHKO_TEST_WORKDIR; $l.WindowStyle = 7; $l.Save()`
	create := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script)
	create.Env = append(os.Environ(),
		"AHKO_TEST_LINK="+link,
		"AHKO_TEST_TARGET="+target,
		"AHKO_TEST_ARGS="+args,
		"AHKO_TEST_WORKDIR="+workdir,
	)
	if output, err := create.CombinedOutput(); err != nil {
		t.Fatalf("create shortcut: %v: %s", err, output)
	}
	if err := Launch(link, privilege); err != nil {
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
