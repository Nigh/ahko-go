package windows

import (
	"encoding/xml"
	"strings"
)

const StartupTaskMarker = "--ahko-startup-task"

// Task Scheduler defaults stop long-running tasks after three days and block
// battery starts. Explicitly opt out for the resident launcher.
type taskXML struct {
	XMLName        xml.Name `xml:"http://schemas.microsoft.com/windows/2004/02/mit/task Task"`
	Version        string   `xml:"version,attr"`
	TriggerEnabled bool     `xml:"Triggers>LogonTrigger>Enabled"`
	TriggerUser    string   `xml:"Triggers>LogonTrigger>UserId"`
	User           string   `xml:"Principals>Principal>UserId"`
	LogonType      string   `xml:"Principals>Principal>LogonType"`
	RunLevel       string   `xml:"Principals>Principal>RunLevel"`
	BlockBattery   bool     `xml:"Settings>DisallowStartIfOnBatteries"`
	StopOnBattery  bool     `xml:"Settings>StopIfGoingOnBatteries"`
	Enabled        bool     `xml:"Settings>Enabled"`
	TimeLimit      string   `xml:"Settings>ExecutionTimeLimit"`
	Command        string   `xml:"Actions>Exec>Command"`
	Arguments      string   `xml:"Actions>Exec>Arguments"`
}

func startupTask(exe, sid string, elevated bool) taskXML {
	level := "LeastPrivilege"
	if elevated {
		level = "HighestAvailable"
	}
	return taskXML{
		Version: "1.2", TriggerEnabled: true, TriggerUser: sid,
		User: sid, LogonType: "InteractiveToken", RunLevel: level,
		Enabled: true, TimeLimit: "PT0S", Command: exe, Arguments: StartupTaskMarker,
	}
}

func startupTaskNeedsElevation(requested, exists bool, runLevel string) bool {
	return requested || exists && strings.EqualFold(runLevel, "HighestAvailable")
}

func startupTaskArgs(path string, exists bool) []string {
	if path == "" {
		return []string{"/Delete", "/TN", `\ahko-go`, "/F"}
	}
	args := []string{"/Create", "/TN", `\ahko-go`, "/XML", path}
	if exists {
		args = append(args, "/F")
	}
	return args
}

func ownsStartupAction(command, arguments string) bool {
	command = strings.Trim(strings.TrimSpace(command), `"`)
	base := command[strings.LastIndexAny(command, `/\`)+1:]
	return strings.EqualFold(base, "ahko.exe") && strings.EqualFold(strings.TrimSpace(arguments), StartupTaskMarker)
}
