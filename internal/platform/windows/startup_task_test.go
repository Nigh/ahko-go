//go:build windows

package windows

import (
	"encoding/xml"
	"os"
	"path/filepath"
	"testing"
)

func TestStartupTaskFileExists(t *testing.T) {
	root := t.TempDir()
	exists, err := startupTaskFileExists(root)
	if err != nil || exists {
		t.Fatalf("missing task = (%v, %v), want (false, nil)", exists, err)
	}
	path := filepath.Join(root, "System32", "Tasks", "ahko-go")
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("task"), 0600); err != nil {
		t.Fatal(err)
	}
	exists, err = startupTaskFileExists(root)
	if err != nil || !exists {
		t.Fatalf("existing task = (%v, %v), want (true, nil)", exists, err)
	}
	if _, err := startupTaskFileExists(""); err == nil {
		t.Fatal("empty SystemRoot accepted")
	}
}

func TestStartupTaskXMLOwnership(t *testing.T) {
	var task taskXML
	data := `<Task xmlns="http://schemas.microsoft.com/windows/2004/02/mit/task"><Actions><Exec><Command>C:\Program Files\ahko.exe</Command><Arguments>--ahko-startup-task</Arguments></Exec></Actions></Task>`
	if err := xml.Unmarshal([]byte(data), &task); err != nil {
		t.Fatal(err)
	}
	if !ownsStartupTask(task) {
		t.Fatalf("did not recognize ahko task XML: %+v", task)
	}
	task.Arguments = ""
	if ownsStartupTask(task) {
		t.Fatalf("accepted task without ownership marker: %+v", task)
	}
}
