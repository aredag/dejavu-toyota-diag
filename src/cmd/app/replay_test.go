package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReplayFiltersNonSamplesAndInvalidRows(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "recordings")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	const name = "fixture-obd.jsonl"
	data := "{\"event\":\"connection\"}\ninvalid\n{\"event\":\"sample\",\"name\":\"Coolant\",\"value\":0,\"time\":\"2026-12-06T16:00:00+02:00\"}\n{\"event\":\"sample\",\"value\":4}\n"
	if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	result, err := replay(root, name)
	if err != nil {
		t.Fatal(err)
	}
	samples := result["samples"].([]M)
	if len(samples) != 1 || samples[0]["value"] != float64(0) || result["skipped"] != 2 {
		t.Fatalf("unexpected replay result: %v", result)
	}
	if _, err := replay(root, "../"+name); err == nil {
		t.Fatal("path outside recordings accepted")
	}
}

func TestReplayRetainsRawPID(t *testing.T) {
	r, err := parseRecording("fixture-obd.jsonl", strings.NewReader(`{"event":"sample","name":"Raw","pid":19,"rawHex":"01","time":"2026-12-06T16:00:00Z"}`))
	if err != nil || len(r["rawSamples"].([]M)) != 1 {
		t.Fatalf("raw replay: %v %v", r, err)
	}
}

func TestInterruptedRecordingKeepsSamplesAndReason(t *testing.T) {
	const sample = `{"event":"sample","name":"Coolant","value":80,"time":"2026-12-07T10:00:00Z"}`
	for _, tc := range []struct {
		ending, reason, lastError string
		skipped                   int
	}{
		{"\n" + `{"event":"error","message":"ERR_DEVICE_NOT_CONNECTED"}`, "", "ERR_DEVICE_NOT_CONNECTED", 0},
		{"\n" + `{"event":"recording_end","reason":"App closed"}`, "App closed", "", 0},
		{"\n" + `{"event":"sample"`, "", "", 1},
	} {
		replay, err := parseRecording("fixture-obd.jsonl", strings.NewReader(sample+tc.ending))
		if err != nil {
			t.Fatal(err)
		}
		summary := replay["summary"].(recordingSummary)
		if len(replay["samples"].([]M)) != 1 || summary.StopReason != tc.reason || summary.LastError != tc.lastError || replay["skipped"] != tc.skipped {
			t.Fatalf("unexpected replay: %v", replay)
		}
	}
}
