package windows

import (
	"reflect"
	"testing"
)

func TestQuoteWindowsArg(t *testing.T) {
	for input, want := range map[string]string{
		"schtasks.exe":              "schtasks.exe",
		`C:\Program Files\ahko.exe`: `"C:\Program Files\ahko.exe"`,
		`C:\Program Files\ahko\`:    `"C:\Program Files\ahko\\"`,
		`path with "quote"`:         `"path with \"quote\""`,
		"":                          `""`,
	} {
		if got := quoteWindowsArg(input); got != want {
			t.Errorf("quoteWindowsArg(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestStartupTaskArgs(t *testing.T) {
	tests := []struct {
		name                      string
		exe                       string
		enabled, elevated, exists bool
		want                      []string
	}{
		{"create standard task", `C:\Program Files\ahko.exe`, true, false, false, []string{"/Create", "/TN", `\ahko-go`, "/TR", `"C:\Program Files\ahko.exe" --ahko-startup-task`, "/SC", "ONLOGON"}},
		{"update existing standard task", `C:\ahko.exe`, true, false, true, []string{"/Create", "/TN", `\ahko-go`, "/TR", `C:\ahko.exe --ahko-startup-task`, "/SC", "ONLOGON", "/F"}},
		{"create elevated task", "ahko.exe", true, true, false, []string{"/Create", "/TN", `\ahko-go`, "/TR", "ahko.exe --ahko-startup-task", "/SC", "ONLOGON", "/RL", "HIGHEST"}},
		{"delete task", "", false, false, true, []string{"/Delete", "/TN", `\ahko-go`, "/F"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := startupTaskArgs(tt.exe, tt.enabled, tt.elevated, tt.exists); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("startupTaskArgs() = %#v, want %#v", got, tt.want)
			}
		})
	}
}
func TestOwnsStartupAction(t *testing.T) {
	for _, tc := range []struct {
		name, command, arguments string
		want                     bool
	}{
		{"ahko marker", `C:\Program Files\ahko.exe`, startupTaskMarker, true},
		{"quoted path", `"C:\Program Files\ahko.exe"`, startupTaskMarker, true},
		{"wrong executable", `C:\Program Files\other.exe`, startupTaskMarker, false},
		{"missing marker", `C:\Program Files\ahko.exe`, "", false},
		{"other path with same basename", `D:\other\ahko.exe`, "--other", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := ownsStartupAction(tc.command, tc.arguments); got != tc.want {
				t.Fatalf("ownsStartupAction(%q, %q) = %v, want %v", tc.command, tc.arguments, got, tc.want)
			}
		})
	}
}

func TestStartupTaskNeedsElevation(t *testing.T) {
	tests := []struct {
		name, runLevel    string
		requested, exists bool
		want              bool
	}{
		{"standard task", "LeastPrivilege", false, true, false},
		{"new elevated task", "", true, false, true},
		{"elevate existing standard task", "LeastPrivilege", true, true, true},
		{"downgrade elevated task", "HighestAvailable", false, true, true},
		{"delete standard task", "LeastPrivilege", false, true, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := startupTaskNeedsElevation(tt.requested, tt.exists, tt.runLevel); got != tt.want {
				t.Fatalf("startupTaskNeedsElevation() = %t, want %t", got, tt.want)
			}
		})
	}
}
