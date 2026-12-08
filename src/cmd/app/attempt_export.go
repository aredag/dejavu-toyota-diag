package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
)

func attemptBundle(root, name string) ([]byte, error) {
	raw, err := readRecording(root, name)
	if err != nil {
		return nil, err
	}
	report, err := parseRecording(name, bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	meta := M{"format": "mytoyota-first-attempt-v1", "version": appVersion, "source": name, "rawVehicleReportsIncluded": false, "rawOBDLogIncluded": true,
		"scope": "Read-only diagnostic attempt; scope is recorded in the raw log"}
	var buffer bytes.Buffer
	archive := zip.NewWriter(&buffer)
	for _, item := range []struct {
		name  string
		value any
	}{{"manifest.json", meta}, {"report.json", report}} {
		entry, err := archive.Create(item.name)
		if err != nil {
			return nil, err
		}
		encoder := json.NewEncoder(entry)
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(item.value); err != nil {
			return nil, err
		}
	}
	entry, err := archive.Create("attempt-obd.jsonl")
	if err != nil {
		return nil, err
	}
	if _, err = entry.Write(raw); err != nil {
		return nil, err
	}
	if err = archive.Close(); err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}
