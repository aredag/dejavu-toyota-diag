package main

import (
	"strings"
	"testing"
)

func TestToyoCatalogOnlyBuildsOfflineCommands(t *testing.T) {
	for _, request := range []toyoCatalogRequest{
		{Mode: "status", Region: "NA"},
		{Mode: "search", Query: "Corolla Cross", Region: "EU"},
		{Mode: "ecus", Query: "hybrid", Region: "JP"},
		{Mode: "vehicles", Query: "Corolla", Region: "NA"},
		{Mode: "ecu-data", ECU: "hybrid", Query: "steer", Region: "NA"},
		{Mode: "ecu-dtcs", ECU: "hybrid", Region: "NA"},
		{Mode: "inspect", Query: "123", Region: "NA"},
	} {
		args, err := buildToyoCatalogArgs(request, `D:\catalog.sqlite`)
		if err != nil {
			t.Fatalf("%+v: %v", request, err)
		}
		joined := strings.ToLower(strings.Join(args, " "))
		for _, forbidden := range []string{"--execute", "--force", "clear", "active-test", "security-access", "uds", "monitor", "scan"} {
			if strings.Contains(joined, forbidden) {
				t.Fatalf("offline request %+v contains forbidden command %q: %v", request, forbidden, args)
			}
		}
	}
}

func TestToyoCatalogRejectsLiveCommandsAndUnsupportedRegions(t *testing.T) {
	for _, request := range []toyoCatalogRequest{
		{Mode: "active-test", Query: "run", Region: "NA"},
		{Mode: "clear-dtc", Query: "all", Region: "NA"},
		{Mode: "raw", Query: "0x22", Region: "NA"},
		{Mode: "search", Query: "LTA", Region: "CN"},
		{Mode: "search", Query: "bad\nsearch", Region: "NA"},
		{Mode: "inspect", Query: "../data", Region: "NA"},
	} {
		if args, err := buildToyoCatalogArgs(request, `D:\catalog.sqlite`); err == nil {
			t.Fatalf("accepted unsafe or invalid request %+v: %v", request, args)
		}
	}
}
