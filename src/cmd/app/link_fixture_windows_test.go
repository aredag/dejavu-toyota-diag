package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func waitLink(t *testing.T, l *Link, predicate func(M) bool) M {
	t.Helper()
	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) {
		view := l.view()
		if predicate(view) {
			return view
		}
		time.Sleep(30 * time.Millisecond)
	}
	t.Fatalf("worker state: %v", l.view())
	return nil
}

func TestJ2534Fixture(t *testing.T) {
	fixture := os.Getenv("MYTOYOTA_FIXTURE_DIR")
	if fixture == "" {
		t.Skip("run smoke_worker.ps1 to build both fixture DLLs")
	}
	for _, arch := range []string{"x86", "x64"} {
		t.Run(arch, func(t *testing.T) {
			makeLink := func(scenarios ...string) *Link {
				launch := 0
				root := t.TempDir()
				profilePath := filepath.Join(root, "data", "catalog", "vehicle-profile.json")
				if err := os.MkdirAll(filepath.Dir(profilePath), 0o700); err != nil {
					t.Fatal(err)
				}
				profile := `{"manufacturer":"FAW Toyota","model":"Corolla Cross Hybrid","modelYear":2026,"modelFamily":"MXGH10L-BHXJBC","engine":"M20G-FXS","market":"China"}`
				if err := os.WriteFile(profilePath, []byte(profile), 0o600); err != nil {
					t.Fatal(err)
				}
				l := &Link{root: root, state: "Offline", diag: newDiagnosticLog(t.TempDir()), connectTimeout: time.Second}
				l.workerCommand = func(mode string) (*exec.Cmd, error) {
					scenario := scenarios[min(launch, len(scenarios)-1)]
					launch++
					cmd := exec.Command(filepath.Join(fixture, arch, "worker.exe"), mode, filepath.Join(fixture, arch, "fixture.dll"))
					cmd.Env = append(os.Environ(), "MYTOYOTA_FIXTURE_SCENARIO="+scenario)
					configureChild(cmd)
					return cmd, nil
				}
				t.Cleanup(func() { l.stop(); waitLink(t, l, func(v M) bool { return v["state"] == "Offline" }) })
				return l
			}
			t.Run("probe", func(t *testing.T) {
				l := makeLink("")
				if err := l.start("probe", false); err != nil {
					t.Fatal(err)
				}
				v := waitLink(t, l, func(v M) bool { return v["state"] == "Probe complete" })
				for _, event := range v["events"].([]M) {
					if event["event"] == "version" && event["api"] == "04.04" {
						return
					}
				}
				t.Fatal("missing version message")
			})
			for _, tc := range []struct{ scenario, expected string }{
				{"open-error", "ERR_DEVICE_NOT_CONNECTED"}, {"read-error", "ERR_FAILED"}, {"timeout", "no OBD mode 01 support bitmap"}, {"hang", "не отвечает"},
			} {
				t.Run(tc.scenario, func(t *testing.T) {
					l := makeLink(tc.scenario)
					if tc.scenario == "timeout" {
						l.connectTimeout = 4 * time.Second
					}
					if err := l.startWithRecording("obd", false, true); err != nil {
						t.Fatal(err)
					}
					v := waitLink(t, l, func(v M) bool { return v["state"] == "Offline" })
					if !strings.Contains(str(v["last"]), tc.expected) {
						t.Fatalf("expected %q: %v", tc.expected, v)
					}
					name := filepath.Base(str(v["recordName"]))
					result, err := replay(l.root, name)
					if err != nil {
						t.Fatal(err)
					}
					summary := result["summary"].(recordingSummary)
					if !summary.Ended || summary.Errors == 0 || summary.BitmapConfirmed {
						t.Fatalf("expected report for failed attempt: %+v", summary)
					}
					if zipped, err := attemptBundle(l.root, name); err != nil || len(zipped) < 1 {
						t.Fatalf("ZIP export: %v", err)
					}

				})
			}
			for _, tc := range []struct{ mode, cal string }{{"ecu:372", "8A2220A16000"}, {"ecu:452", "897BF6006000"}} {
				t.Run(tc.mode, func(t *testing.T) {
					l := makeLink("")
					if err := l.startWithRecording(tc.mode, false, true); err != nil {
						t.Fatal(err)
					}
					v := waitLink(t, l, func(v M) bool { return v["state"] == "Offline" })
					r, err := replay(l.root, filepath.Base(str(v["recordName"])))
					if err != nil {
						t.Fatal(err)
					}
					frames := r["summary"].(recordingSummary).ToyotaFrames
					if len(frames) != 1 || frames[0]["did"] != "F181" || frames[0]["state"] != "reply" || len(arr(frames[0]["matchedCalibrations"])) != 1 || arr(frames[0]["matchedCalibrations"])[0] != tc.cal {
						t.Fatalf("identity %v", frames)
					}
				})
			}
			for _, tc := range []struct {
				mode, expected, scenario string
				count                    int
			}{
				{"ecu-check:372", "confirmed", "", 1}, {"ecu-check:148", "unidentified", "", 1}, {"ecu-check:489", "skipped", "", 3}, {"ecu-check:372", "timeout", "timeout", 1},
			} {
				t.Run(tc.expected, func(t *testing.T) {
					l := makeLink(tc.scenario)
					// Let the ECU request deadline expire before the worker watchdog.
					l.connectTimeout = 4 * time.Second
					if err := l.startWithRecording(tc.mode, false, true); err != nil {
						t.Fatal(err)
					}
					v := waitLink(t, l, func(v M) bool { return v["state"] == "Offline" })
					r, err := replay(l.root, filepath.Base(str(v["recordName"])))
					if err != nil {
						t.Fatal(err)
					}
					rows := r["summary"].(recordingSummary).CandidateResults
					raw, err := l.diag.exportGlobal()
					if err != nil {
						t.Fatal(err)
					}
					var logged []M
					for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
						var event M
						if err := json.Unmarshal([]byte(line), &event); err != nil {
							t.Fatal(err)
						}
						if event["code"] == "VCI_ECU_CANDIDATE" {
							logged = append(logged, obj(event["detail"]))
						}
					}
					if len(logged) != len(rows) {
						t.Fatalf("global candidates: %v, replay: %v", logged, rows)
					}
					for i, row := range logged {
						if row["state"] != rows[i]["state"] || row["order"] != rows[i]["order"] {
							t.Fatalf("global candidate %v differs from replay %v", row, rows[i])
						}
					}
					if len(rows) != tc.count {
						t.Fatalf("candidate count: %v", rows)
					}
					for i, row := range rows {
						if row["state"] != tc.expected || num(row["order"]) != float64(i+1) {
							t.Fatalf("candidate result %v", rows)
						}
					}
				})
			}
			t.Run("toyota-engine-read-only", func(t *testing.T) {
				l := makeLink("")
				if err := l.startWithRecording("toyota", false, true); err != nil {
					t.Fatal(err)
				}
				view := waitLink(t, l, func(v M) bool {
					count := 0
					for _, ev := range v["events"].([]M) {
						if ev["event"] == "toyota_frame" && ev["state"] == "reply" {
							count++
						}
					}
					return v["state"] == "Connected" && count >= 5
				})
				l.stop()
				waitLink(t, l, func(v M) bool { return v["state"] == "Offline" })
				replayed, err := replay(l.root, filepath.Base(str(view["recordName"])))
				if err != nil {
					t.Fatal(err)
				}
				rows := replayed["summary"].(recordingSummary).ToyotaFrames
				if len(rows) < 5 || rows[0]["did"] != "0100" || rows[2]["hex"] != "AB000000" {
					t.Fatalf("wrong Toyota replay: %v", rows)
				}
			})
			t.Run("toyota-engine-negative", func(t *testing.T) {
				l := makeLink("toyota-negative")
				if err := l.startWithRecording("toyota", false, true); err != nil {
					t.Fatal(err)
				}
				view := waitLink(t, l, func(v M) bool { return v["state"] == "Offline" })
				if !strings.Contains(str(view["last"]), "NRC 31") {
					t.Fatalf("wrong negative result: %v", view)
				}
			})
			t.Run("worker-interrupted-after-samples", func(t *testing.T) {
				l := makeLink("")
				if err := l.startWithRecording("obd", false, true); err != nil {
					t.Fatal(err)
				}
				view := waitLink(t, l, func(v M) bool { return v["state"] == "Connected" && len(v["values"].([]M)) > 0 })
				l.mu.Lock()
				err := l.cmd.Process.Kill()
				l.mu.Unlock()
				if err != nil {
					t.Fatal(err)
				}
				waitLink(t, l, func(v M) bool { return v["state"] == "Offline" && v["recording"] == false })
				replayed, err := replay(l.root, filepath.Base(str(view["recordName"])))
				if err != nil {
					t.Fatal(err)
				}
				if len(replayed["samples"].([]M)) == 0 || replayed["summary"].(recordingSummary).LastError == "" {
					t.Fatalf("interrupted recording: %v", replayed)
				}
			})
			t.Run("reconnect-record-stop", func(t *testing.T) {
				l := makeLink("open-error", "")
				if err := l.startWithRecording("obd", true, true); err != nil {
					t.Fatal(err)
				}
				waitLink(t, l, func(v M) bool { return v["state"] == "Reconnecting" })
				v := waitLink(t, l, func(v M) bool { return v["state"] == "Connected" && len(v["values"].([]M)) == 3 })
				if v["values"].([]M)[0]["value"] != float64(80) || v["values"].([]M)[2]["value"] != float64(3) {
					t.Fatalf("unexpected temperature: %v", v["values"])
				}
				data, err := os.ReadFile(str(v["recordName"]))
				if err != nil || !strings.Contains(string(data), "Worker started") || !strings.Contains(string(data), "reconnect") {
					t.Fatalf("missing startup or reconnect in recording, err=%v: %s", err, data)
				}
				waitLink(t, l, func(v M) bool {
					result, err := replay(l.root, filepath.Base(str(v["recordName"])))
					return err == nil && len(result["samples"].([]M)) > 0
				})
				l.stop()
				waitLink(t, l, func(v M) bool { return v["state"] == "Offline" && v["recording"] == false })
				result, err := replay(l.root, filepath.Base(str(v["recordName"])))
				if err != nil {
					t.Fatal(err)
				}
				summary := result["summary"].(recordingSummary)
				if summary.Attempts != 2 || summary.Reconnects != 1 || !summary.BitmapConfirmed || !summary.Ended || summary.Replies < 2 || summary.Errors == 0 {
					t.Fatalf("unexpected summary: %+v", summary)
				}

			})
		})
	}
}
