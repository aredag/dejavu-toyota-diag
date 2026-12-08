package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGTSEMembershipAcrossExports(t *testing.T) {
	matches, err := filepath.Glob(filepath.Join("..", "..", "..", "data", "raw", "gtse", "*.gtse"))
	if err != nil || len(matches) == 0 {
		t.Skip("local GTSE archives unavailable")
	}
	raw, err := os.ReadFile(matches[0])
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	first := filepath.Join(dir, "first.gtse")
	second := filepath.Join(dir, "second.gtse")
	if err = os.WriteFile(first, raw, 0600); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(second, raw, 0600); err != nil {
		t.Fatal(err)
	}
	store := &Store{Records: map[string]Record{}, Archives: map[string]string{}}
	count, err := store.ingest(first)
	if err != nil || count == 0 {
		t.Fatalf("first: %d %v", count, err)
	}
	again, err := store.ingest(second)
	if err != nil || again != 0 {
		t.Fatalf("repeat: %d %v", again, err)
	}
	for _, record := range store.Records {
		if !containsSource(record, "first.gtse") || !containsSource(record, "second.gtse") {
			t.Fatal("missing archive membership")
		}
	}
}
