package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestOBDIdentityStoresVINLocallyAndReturnsOnlyMaskedValue(t *testing.T) {
	root := t.TempDir()
	vin := "1HGCM82633A004352"
	input := M{
		"status": "candidate_data_received", "responseCAN": "0x7E8",
		"supportedPIDs": []any{"02", "04", "06"}, "vin": vin, "vinStatus": "received",
		"calibrationStatus": "received", "calibrationIDs": []any{"TEST-CAL-ID"},
		"cvnStatus": "received", "cvns": []any{"01020304"},
	}
	public, err := storeOBDIdentity(root, input)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(obdIdentityPath(root))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), vin) {
		t.Fatal("full VIN was not retained in the local private file")
	}
	if _, exists := public["vin"]; exists {
		t.Fatalf("public identity contains raw VIN: %#v", public)
	}
	if public["vinMasked"] != "•••••••••••••4352" || public["vehicleStatus"] != "candidate_not_decoded" {
		t.Fatalf("public identity is not masked/candidate-only: %#v", public)
	}
	encoded, err := json.Marshal(public)
	if err != nil || strings.Contains(string(encoded), vin) {
		t.Fatalf("public result exposed VIN: %s, err=%v", encoded, err)
	}
	reloaded := loadPublicOBDIdentity(root)
	if _, exists := reloaded["vin"]; exists || reloaded["vinMasked"] != public["vinMasked"] {
		t.Fatalf("reloaded identity was not safely redacted: %#v", reloaded)
	}
}

func TestOBDIdentityRejectsInvalidVINAndDoesNotPersistIt(t *testing.T) {
	root := t.TempDir()
	public, err := storeOBDIdentity(root, M{"vin": "BADVIN", "vinStatus": "received", "status": "candidate_not_decoded"})
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(obdIdentityPath(root))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "BADVIN") || public["vinStatus"] != "invalid_response" || public["vinMasked"] != "" {
		t.Fatalf("invalid VIN leaked or was not rejected: file=%s public=%#v", data, public)
	}
}
