package main

import (
	"os"
	"path/filepath"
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

func TestRouteProfileScope(t *testing.T) {
	root := t.TempDir()
	profile := filepath.Join(root, "data", "catalog", "vehicle-profile.json")
	if err := os.MkdirAll(filepath.Dir(profile), 0o700); err != nil {
		t.Fatal(err)
	}
	valid := `{"manufacturer":"FAW Toyota","model":"Corolla Cross Hybrid","modelYear":2026,"modelFamily":"MXGH10L-BHXJBC","engine":"M20G-FXS","market":"China"}`
	if err := os.WriteFile(profile, []byte(valid), 0o600); err != nil {
		t.Fatal(err)
	}
	if !routeProfileMatches(root) {
		t.Fatal("exact FAW target profile should match saved route evidence")
	}
	other := `{"manufacturer":"Toyota","model":"RAV4 Hybrid","modelYear":2023,"modelFamily":"XA50","engine":"A25A-FXS","market":"North America"}`
	if err := os.WriteFile(profile, []byte(other), 0o600); err != nil {
		t.Fatal(err)
	}
	if routeProfileMatches(root) {
		t.Fatal("another Toyota model must not match FAW-specific route evidence")
	}
}

func TestLinkBlocksRouteForOtherVehicleProfile(t *testing.T) {
	root := t.TempDir()
	profile := filepath.Join(root, "data", "catalog", "vehicle-profile.json")
	if err := os.MkdirAll(filepath.Dir(profile), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(profile, []byte(`{"manufacturer":"Toyota","model":"RAV4 Hybrid","modelYear":2023,"modelFamily":"XA50","engine":"A25A-FXS","market":"North America"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	link := &Link{root: root}
	for _, mode := range []string{"ecu:372", "ecu-check:372", "toyota"} {
		if err := link.startWithRecording(mode, false, false); err == nil {
			t.Errorf("%s was allowed for a different vehicle profile", mode)
		}
		if link.cmd != nil {
			t.Fatalf("%s started a worker despite profile mismatch", mode)
		}
	}
}
