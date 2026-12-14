//go:build windows

package windows

import (
	"fmt"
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
		requested        scanner.Privilege
		normal, elevated bool
	}{
		{scanner.Admin, true, false},
		{scanner.Standard, false, true},
	} {
		if normal, elevated := privilegeChange(tc.requested, false), privilegeChange(tc.requested, true); normal != tc.normal || elevated != tc.elevated {
			t.Errorf("requested %v: normal %v, elevated %v; want %v, %v", tc.requested, normal, elevated, tc.normal, tc.elevated)
		}
	}
}

func TestLauncherElevation(t *testing.T) {
	for _, tc := range []struct {
		arg                      string
		err                      error
		wantPrompt, wantRelaunch bool
	}{
		{"", nil, true, true},
		{"", fmt.Errorf("runas: %w", windows.ERROR_CANCELLED), true, false},
		{StartupTaskMarker, windows.ERROR_ACCESS_DENIED, true, false},
		{"--elevated", nil, false, false},
		{"--confirm-update", nil, false, false},
	} {
		prompted := false
		relaunched, err := elevateLauncher("ahko.exe", []string{tc.arg}, func(path, verb string, args ...string) error {
			prompted = true
			if path != "ahko.exe" || verb != "runas" || len(args) != 1 || args[0] != "--elevated" {
				t.Fatalf("unexpected elevation request: %s %s %v", path, verb, args)
			}
			return tc.err
		})
		if prompted != tc.wantPrompt || relaunched != tc.wantRelaunch || (err == nil) != tc.wantRelaunch {
			t.Errorf("%q (%v): prompted=%v relaunched=%v err=%v", tc.arg, tc.err, prompted, relaunched, err)
		}
	}
}

func TestElevationRetry(t *testing.T) {
	for _, tc := range []struct {
		verb string
		err  error
		want bool
	}{
		{"open", windows.ERROR_ELEVATION_REQUIRED, true},
		{"runas", windows.ERROR_ELEVATION_REQUIRED, false},
		{"open", windows.ERROR_CANCELLED, false},
		{"open", windows.ERROR_ACCESS_DENIED, false},
	} {
		if got := needsElevationRetry(tc.verb, tc.err); got != tc.want {
			t.Errorf("%s: %v: retry = %v, want %v", tc.verb, tc.err, got, tc.want)
		}
	}
}

func TestRequireStandardRejectsUnknownToken(t *testing.T) {
	if err := requireStandard(0); err == nil {
		t.Fatal("accepted an invalid token as a standard user")
	}
}

func desktopElevated(t *testing.T) bool {
	t.Helper()
	hwnd := windows.GetShellWindow()
	if hwnd == 0 {
		t.Skip("no interactive shell")
	}
	var pid uint32
	if _, err := windows.GetWindowThreadProcessId(hwnd, &pid); err != nil {
		t.Fatal(err)
	}
	process, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		t.Fatal(err)
	}
	defer windows.CloseHandle(process)
	var token windows.Token
	if err := windows.OpenProcessToken(process, windows.TOKEN_QUERY, &token); err != nil {
		t.Fatal(err)
	}
	defer token.Close()
	elevated, err := tokenElevated(token)
	if err != nil {
		t.Fatal(err)
	}
	return elevated
}

func TestDesktopHelperShortcut(t *testing.T) {
	testShortcut(t, "standard helper.lnk", desktopElevated(t), func(path string, _ scanner.Privilege) error {
		return launchStandard(windows.GetCurrentProcessToken(), path)
	})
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
	}
	mustRefuse := elevated && desktopElevated(t)
	testShortcut(t, "target.lnk", mustRefuse, Launch)
	testShortcut(t, "[-]target.lnk", mustRefuse, Launch)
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

func testShortcut(t *testing.T, name string, mustRefuse bool, launch func(string, scanner.Privilege) error) {
	t.Helper()
	root := t.TempDir()
	workdir := filepath.Join(root, "start here")
	if err := os.Mkdir(workdir, 0755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, name)
	marker := filepath.Join(root, "working-directory.txt")
	target, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	args := `--record-standard "` + marker + `"`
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
	items, err := scanner.Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].Path != link || items[0].Privilege != scanner.Standard {
		t.Fatalf("expected standard-user shortcut %q, got %+v", link, items)
	}
	// Some Windows runners have an elevated shell and no standard desktop.
	// The helper must refuse that token rather than launch as administrator.
	err = launch(items[0].Path, items[0].Privilege)
	if mustRefuse {
		if err != windows.ERROR_ACCESS_DENIED {
			t.Fatalf("elevated desktop: expected refusal, got %v", err)
		}
		return
	}
	if err != nil {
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
