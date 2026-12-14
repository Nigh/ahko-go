package windows

import (
	"encoding/xml"
	"slices"
	"testing"
)

func TestStartupTask(t *testing.T) {
	const exe = `C:\工具 & Apps\ahko.exe`
	const sid = "S-1-5-21-123-456-789-1000"
	for _, test := range []struct {
		admin bool
		level string
	}{{false, "LeastPrivilege"}, {true, "HighestAvailable"}} {
		data, err := xml.Marshal(startupTask(exe, sid, test.admin))
		if err != nil {
			t.Fatal(err)
		}
		var task taskXML
		if err := xml.Unmarshal(data, &task); err != nil {
			t.Fatal(err)
		}
		if !task.Enabled || !task.TriggerEnabled || task.TriggerUser != sid || task.User != sid ||
			task.LogonType != "InteractiveToken" || task.RunLevel != test.level || task.Command != exe ||
			task.Arguments != "--ahko-startup-task" || task.TimeLimit != "PT0S" || task.BlockBattery || task.StopOnBattery {
			t.Fatalf("unexpected logon task: %s", data)
		}
	}
}

func TestStartupTaskArgs(t *testing.T) {
	const path = `C:\Temp Dir\task.xml`
	for _, test := range []struct {
		path   string
		exists bool
		want   []string
	}{
		{path, false, []string{"/Create", "/TN", `\ahko-go`, "/XML", path}},
		{path, true, []string{"/Create", "/TN", `\ahko-go`, "/XML", path, "/F"}},
		{"", true, []string{"/Delete", "/TN", `\ahko-go`, "/F"}},
	} {
		if got := startupTaskArgs(test.path, test.exists); !slices.Equal(got, test.want) {
			t.Errorf("got %q, want %q", got, test.want)
		}
	}
}

func TestOwnsStartupAction(t *testing.T) {
	for _, tc := range []struct {
		name, command, arguments string
		want                     bool
	}{
		{"ahko marker", `C:\Program Files\ahko.exe`, StartupTaskMarker, true},
		{"quoted path", `"C:\Program Files\ahko.exe"`, StartupTaskMarker, true},
		{"wrong executable", `C:\Program Files\other.exe`, StartupTaskMarker, false},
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
