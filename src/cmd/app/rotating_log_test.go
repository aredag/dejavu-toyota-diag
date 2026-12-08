package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGlobalLogRetainsOnlyBoundedSegments(t *testing.T) {
	dir := t.TempDir()
	old := filepath.Join(dir, "older-app.jsonl")
	if err := os.WriteFile(old, []byte("preserve"), 0600); err != nil {
		t.Fatal(err)
	}
	log := rotatingLog{dir: dir, prefix: "20261206-120000.000-100", maxFiles: 5, maxBytes: 20}
	for i := 0; i < 20; i++ {
		if err := log.append([]byte("{\"sample\":1}\n")); err != nil {
			t.Fatal(err)
		}
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, e := range entries {
		if !globalLogName.MatchString(e.Name()) {
			continue
		}
		info, err := e.Info()
		if err != nil || info.Size() > 20 {
			t.Fatalf("file exceeded bound: %v %v", info, err)
		}
		count++
	}
	if count != 5 {
		t.Fatalf("expected 5 segments, got %d", count)
	}
	if data, err := os.ReadFile(old); err != nil || string(data) != "preserve" {
		t.Fatal("unmanaged log changed")
	}
}
