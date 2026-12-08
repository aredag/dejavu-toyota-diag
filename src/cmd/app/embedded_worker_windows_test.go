//go:build windows

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestEmbeddedWorkerProbe(t *testing.T) {
	dir := os.Getenv("MYTOYOTA_FIXTURE_DIR")
	if dir == "" {
		t.Skip("fixture not configured")
	}
	path, err := extractWorker()
	if err != nil {
		t.Fatal(err)
	}
	defer removeExtractedWorker(path)
	data, err := exec.Command(path, "probe", filepath.Join(dir, "x86", "fixture.dll")).CombinedOutput()
	if err != nil || !strings.Contains(string(data), `"event":"version"`) {
		t.Fatalf("embedded worker probe: %v %s", err, data)
	}
}
