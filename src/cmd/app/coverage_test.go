package main

import (
	"testing"

	"mytoyota/internal/ecumap"
)

func TestCoverageSeedsOfflineRouteCatalog(t *testing.T) {
	store := &Store{Root: t.TempDir(), Records: map[string]Record{}, Archives: map[string]string{}}
	result, err := store.coverage("", "", false, "")
	if err != nil {
		t.Fatal(err)
	}
	ecus, ok := result["ecus"].([]M)
	if !ok {
		t.Fatalf("coverage ecus have type %T", result["ecus"])
	}
	if len(ecus) != len(ecumap.Routes()) {
		t.Fatalf("got %d offline ECUs, want %d", len(ecus), len(ecumap.Routes()))
	}
	for _, ecu := range ecus {
		if ecu["catalogOnly"] != true || ecu["connected"] != nil {
			t.Errorf("offline ECU %v was presented as observed: %#v", ecu["id"], ecu)
		}
	}
}
