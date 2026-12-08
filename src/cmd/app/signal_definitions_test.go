package main

import (
	"strings"
	"testing"
)

func TestImportSignalCandidatesPreservesProvenanceAndDeduplicates(t *testing.T) {
	root := t.TempDir()
	const source = "https://example.invalid/signals.csv"
	const commit = "0123456789012345678901234567890123456789"
	first := "id,name,unit,vehicle,formula\nX1,Example,A,RAV4 XA50,x*0.1\n"
	count, err := importOBDbCSV(root, strings.NewReader(first), source, commit, "CC0-1.0")
	if err != nil || count != 1 {
		t.Fatalf("first import = %d, %v", count, err)
	}
	count, err = importOBDbCSV(root, strings.NewReader("id,name,unit\nX1,Example,A\n"), source, commit, "CC0-1.0")
	if err != nil || count != 0 {
		t.Fatalf("duplicate import = %d, %v", count, err)
	}
	got := loadSignalDefinitions(root)
	if len(got.Definitions) != 1 {
		t.Fatalf("want one definition, got %d", len(got.Definitions))
	}
	item := got.Definitions[0]
	if item.Confidence != "unverified" || item.Status != "candidate" || item.Vehicle != "RAV4 XA50" || item.License != "CC0-1.0" {
		t.Fatalf("provenance/status lost: %#v", item)
	}
}

func TestImportSignalCandidatesRequiresProvenanceAndValidCSV(t *testing.T) {
	root := t.TempDir()
	for _, tc := range []struct {
		name, csv, url, commit, license string
	}{
		{"missing-url", "id,name\nX,Signal\n", "", "abc", "MIT"},
		{"missing-commit", "id,name\nX,Signal\n", "https://example.invalid", "", "MIT"},
		{"missing-license", "id,name\nX,Signal\n", "https://example.invalid", "abc", ""},
		{"invalid-url", "id,name\nX,Signal\n", "ftp://example.invalid", "abc", "MIT"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := importOBDbCSV(root, strings.NewReader(tc.csv), tc.url, tc.commit, tc.license); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
	if _, err := importOBDbCSV(root, strings.NewReader("id,name\nX,\"broken\n"), "https://example.invalid", "abc", "MIT"); err == nil {
		t.Fatal("expected malformed CSV error")
	}
}

func TestImportOBDbJSONPreservesRouteAndInertFormatAsCandidate(t *testing.T) {
	root := t.TempDir()
	const input = `{"notice":"CC BY-SA 4.0","commands":[{"hdr":"700","rax":"708","cmd":{"22":"0103"},"freq":30,"signals":[{"id":"CCROSS_TEST","name":"Test signal","path":"Engine","fmt":{"bix":8,"len":16,"mul":0.1,"div":2}}]}]}`
	const source = "https://github.com/OBDb/Toyota-Corolla-Cross/blob/0123456789012345678901234567890123456789/signalsets/v3/default.json"
	const commit = "0123456789012345678901234567890123456789"
	count, err := importOBDbJSON(root, strings.NewReader(input), source, commit, "CC-BY-SA-4.0")
	if err != nil || count != 1 {
		t.Fatalf("first import = %d, %v", count, err)
	}
	count, err = importOBDbJSON(root, strings.NewReader(input), source, commit, "CC-BY-SA-4.0")
	if err != nil || count != 0 {
		t.Fatalf("duplicate import = %d, %v", count, err)
	}
	got := loadSignalDefinitions(root)
	if len(got.Definitions) != 1 {
		t.Fatalf("want one definition, got %d", len(got.Definitions))
	}
	item := got.Definitions[0]
	if item.Source != "imported-obdb-v3-json" || item.Status != "candidate" || item.Confidence != "unverified" || item.RequestID != "700" || item.ResponseID != "708" || item.Request != "22 0103" || item.Frequency != "30" || item.Vehicle != "Toyota Corolla Cross (OBDb)" || item.Market != "unspecified" {
		t.Fatalf("candidate provenance/route lost: %#v", item)
	}
	if !strings.Contains(item.Format, `"mul":0.1`) || !strings.Contains(item.Notes, "не исполняется") {
		t.Fatalf("format metadata should be preserved inertly: %#v", item)
	}
}

func TestImportOBDbJSONRejectsMalformedCommandWithoutSavingPartialData(t *testing.T) {
	root := t.TempDir()
	const malformed = `{"commands":[{"hdr":"not-a-can-id","rax":"708","cmd":{"22":"0103"},"signals":[{"id":"X","name":"X","fmt":{"len":8}}]}]}`
	if _, err := importOBDbJSON(root, strings.NewReader(malformed), "https://example.invalid/source.json", "abc", "CC0-1.0"); err == nil {
		t.Fatal("invalid CAN ID accepted")
	}
	if got := len(loadSignalDefinitions(root).Definitions); got != 0 {
		t.Fatalf("malformed import saved %d partial definitions", got)
	}
}

func TestTraceDecodeHexVectors(t *testing.T) {
	for _, tc := range []struct {
		hex, field, want string
	}{
		{"03 22 F1 81", "did", "0xF181"},
		{"03 62 F1 81", "did", "0xF181"},
		{"03 7F 22 31", "nrc", "0x31"},
		{"05 7F 22 31", "transport", "invalid-length"},
		{"10 0A 62 F1 81 00 00 00", "transport", "not-decoded"},
		{"0G", "error", "Некорректный HEX"},
	} {
		t.Run(tc.hex, func(t *testing.T) {
			got := traceDecodeHex(tc.hex)
			if str(got[tc.field]) != tc.want {
				t.Fatalf("%s = %#v, want %q", tc.field, got[tc.field], tc.want)
			}
		})
	}
}
