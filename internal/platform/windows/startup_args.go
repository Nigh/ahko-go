package windows

import "strings"

const startupTaskMarker = "--ahko-startup-task"

func quoteWindowsArg(value string) string {
	if value != "" && !strings.ContainsAny(value, " \t\"") {
		return value
	}
	var b strings.Builder
	b.WriteByte('"')
	backslashes := 0
	for _, r := range value {
		if r == '\\' {
			backslashes++
			continue
		}
		if r == '"' {
			b.WriteString(strings.Repeat("\\", backslashes*2+1))
			b.WriteRune(r)
			backslashes = 0
			continue
		}
		b.WriteString(strings.Repeat("\\", backslashes))
		backslashes = 0
		b.WriteRune(r)
	}
	b.WriteString(strings.Repeat("\\", backslashes*2))
	b.WriteByte('"')
	return b.String()
}

func startupTaskNeedsElevation(requested, exists bool, runLevel string) bool {
	return requested || exists && strings.EqualFold(runLevel, "HighestAvailable")
}

func startupTaskArgs(exe string, enabled, elevated, exists bool) []string {
	if !enabled {
		return []string{"/Delete", "/TN", `\ahko-go`, "/F"}
	}
	args := []string{"/Create", "/TN", `\ahko-go`, "/TR", quoteWindowsArg(exe) + " " + startupTaskMarker, "/SC", "ONLOGON"}
	if exists {
		args = append(args, "/F")
	}
	if elevated {
		args = append(args, "/RL", "HIGHEST")
	}
	return args
}

func ownsStartupAction(command, arguments string) bool {
	command = strings.Trim(strings.TrimSpace(command), `"`)
	base := command[strings.LastIndexAny(command, `/\`)+1:]
	return strings.EqualFold(base, "ahko.exe") && strings.EqualFold(strings.TrimSpace(arguments), startupTaskMarker)
}
