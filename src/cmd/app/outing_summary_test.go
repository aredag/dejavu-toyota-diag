package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAnonymousOutingNeverCopiesVINOrFreeText(t *testing.T) {
	root := t.TempDir()
	for _, d := range []string{"data/catalog", "recordings"} {
		if err := os.MkdirAll(filepath.Join(root, d), 0700); err != nil {
			t.Fatal(err)
		}
	}
	vin := "TESTVIN1234567890"
	if len(vin) != 17 {
		t.Fatal("fixture VIN")
	}
	if err := os.WriteFile(filepath.Join(root, "data/catalog/vehicle-profile.json"), []byte(`{"vin":"`+vin+`"}`), 0600); err != nil {
		t.Fatal(err)
	}
	health := `{"data":{"vin":"` + vin + `","pcTime":"2026-01-02T03:04:05Z","ecu":[{"ecuInfo":{"ecuId":372,"hasConnected":true,"description":"` + vin + ` secret path"}}]}}`
	if err := os.WriteFile(filepath.Join(root, "data/catalog/latest-health-check-cache.json"), []byte(health), 0600); err != nil {
		t.Fatal(err)
	}
	name := vin + "-obd.jsonl"
	raw := `{"event":"sample","time":"2026-01-02T03:04:05Z","name":"Engine speed","value":0,"unit":"rpm","vin":"` + vin + `"}` + "\n" + `{"event":"sample","time":"2026-01-02T03:04:06Z","name":"` + vin + `","value":12,"unit":"secret"}` + "\n"
	if err := os.WriteFile(filepath.Join(root, "recordings", name), []byte(raw), 0600); err != nil {
		t.Fatal(err)
	}
	store := &Store{Records: map[string]Record{}, Archives: map[string]string{}}
	sel := outingSelection{Health: "builtin", Recording: []string{name}, Anonymous: true}
	files, err := anonymousOutingFiles(root, sel, store)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 2 {
		t.Fatalf("files: %v", files)
	}
	zipBytes, err := makeOutingZIPWithMode(files, true)
	if err != nil {
		t.Fatal(err)
	}
	z, err := zip.NewReader(bytes.NewReader(zipBytes), int64(len(zipBytes)))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range z.File {
		r, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		payload, err := io.ReadAll(r)
		r.Close()
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(strings.ToUpper(f.Name), vin) || bytes.Contains(bytes.ToUpper(payload), []byte(vin)) || bytes.Contains(payload, []byte("secret")) {
			t.Fatalf("private content in %s", f.Name)
		}
		var parsed any
		if err = json.Unmarshal(payload, &parsed); err != nil {
			t.Fatal(err)
		}
	}
	if _, err = anonymousOutingFiles(root, outingSelection{Log: true}, store); err == nil {
		t.Fatal("raw journal was permitted in anonymized summary")
	}
}
func TestRawOutingManifestExplicitlyWarns(t *testing.T) {
	data, err := makeOutingZIPWithMode([]outingFile{{Name: "j2534/test-obd.jsonl", Kind: "j2534", Status: "raw_not_evaluated", Size: 3, data: []byte("abc")}}, false)
	if err != nil {
		t.Fatal(err)
	}
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	r, err := z.File[0].Open()
	if err != nil {
		t.Fatal(err)
	}
	b, err := io.ReadAll(r)
	r.Close()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(b, []byte("raw_may_contain_vin")) || !bytes.Contains(b, []byte("raw_not_evaluated")) {
		t.Fatalf("missing privacy or status: %s", b)
	}
}

func TestGTSESessionRequiresKnownPathShape(t *testing.T) {
	if got := gtseSession("20261205181410/20261205181634401/data.json"); got != "20261205181410" {
		t.Fatalf("session %q", got)
	}
	for _, v := range []string{"VIN-SECRET/data.json", "2026120518141x/data.json", "20261205181410"} {
		if gtseSession(v) != "" {
			t.Fatalf("accepted non-session %q", v)
		}
	}
}
