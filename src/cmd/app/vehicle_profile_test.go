package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSaveVehicleProfilePreservesLocalFields(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "data", "catalog", "vehicle-profile.json")
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(`{"profileId":"local-car","vin":"LOCAL-VIN","adapter":{"j2534Verified":true},"capabilities":{"writeEnabled":false},"localEvidenceNote":"keep this"}`), 0600); err != nil {
		t.Fatal(err)
	}

	profile, err := saveVehicleProfile(root, vehicleProfileInput{
		Manufacturer: " Toyota ", Model: " RAV4 Hybrid ", ModelYear: 2023,
		ModelFamily: "XA50", Engine: "A25A-FXS", Market: "North America",
	})
	if err != nil {
		t.Fatal(err)
	}
	if profile["manufacturer"] != "Toyota" || profile["model"] != "RAV4 Hybrid" || profile["modelYear"] != 2023 {
		t.Fatalf("profile was not normalized: %#v", profile)
	}
	if profile["profileId"] != "local-car" || profile["vin"] != "LOCAL-VIN" {
		t.Fatalf("local identity fields were not preserved: %#v", profile)
	}
	if obj(profile["adapter"])["j2534Verified"] != true || obj(profile["capabilities"])["writeEnabled"] != false {
		t.Fatalf("local capability fields were not preserved: %#v", profile)
	}
	if profile["localEvidenceNote"] != "keep this" {
		t.Fatalf("unrecognized local metadata was not preserved: %#v", profile)
	}
	if routeProfileMatches(root) {
		t.Fatal("non-target profile must not enable FAW route reads")
	}
}

func TestVehicleProfileValidation(t *testing.T) {
	cases := []struct {
		name  string
		input vehicleProfileInput
		valid bool
	}{
		{"manual other model", vehicleProfileInput{Manufacturer: "Toyota", Model: "RAV4", ModelYear: 2023}, true},
		{"missing make", vehicleProfileInput{Model: "RAV4"}, false},
		{"missing model", vehicleProfileInput{Manufacturer: "Toyota"}, false},
		{"year too old", vehicleProfileInput{Manufacturer: "Toyota", Model: "Corolla", ModelYear: 1885}, false},
		{"year too new", vehicleProfileInput{Manufacturer: "Toyota", Model: "Corolla", ModelYear: 2101}, false},
		{"control character", vehicleProfileInput{Manufacturer: "Toyota\n", Model: "Corolla"}, false},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			err := validateVehicleProfileRequest(test.input)
			if (err == nil) != test.valid {
				t.Fatalf("valid=%v, err=%v", test.valid, err)
			}
		})
	}
}
