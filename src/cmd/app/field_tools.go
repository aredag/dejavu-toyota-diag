package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const outingLimit = 64 << 20

type outingSelection struct {
	Health    string   `json:"health"`
	GTSE      []string `json:"gtse"`
	GTSR      []string `json:"gtsr"`
	Recording []string `json:"recording"`
	Log       bool     `json:"log"`
	Anonymous bool     `json:"anonymous"`
}

type outingFile struct {
	Name       string `json:"name"`
	Size       int64  `json:"size"`
	Kind       string `json:"kind,omitempty"`
	Status     string `json:"status,omitempty"`
	Diagnostic M      `json:"diagnostic,omitempty"`
	path       string
	data       []byte
}

func gtseFiles(root string) []string {
	dir := filepath.Join(root, "data", "raw", "gtse")
	entries, _ := os.ReadDir(dir)
	names := []string{}
	for _, entry := range entries {
		if entry.Type().IsRegular() && strings.EqualFold(filepath.Ext(entry.Name()), ".gtse") {
			names = append(names, entry.Name())
		}
	}
	return names
}

func outingFiles(root string, selection outingSelection, log []byte, active string) ([]outingFile, error) {
	if len(selection.GTSE)+len(selection.GTSR)+len(selection.Recording) > 64 {
		return nil, fmt.Errorf("Выберите до 64 файлов")
	}
	files := []outingFile{}
	total := int64(0)
	seen := map[string]bool{}
	add := func(path, name string) error {
		if seen[name] {
			return nil
		}
		info, err := os.Lstat(path)
		if err != nil || !info.Mode().IsRegular() {
			return fmt.Errorf("Файл недоступен: %s", name)
		}
		if info.Size() > outingLimit-total {
			return fmt.Errorf("Размер выбранных файлов превышает 64 МиБ")
		}
		files = append(files, outingFile{Name: name, Size: info.Size(), Kind: strings.SplitN(name, "/", 2)[0], Status: "raw_not_evaluated", path: path})
		total += info.Size()
		seen[name] = true
		return nil
	}
	if selection.Health != "" {
		path := healthPath(root, selection.Health)
		if path == "" {
			return nil, fmt.Errorf("Неизвестный Health Check")
		}
		snapshot, stamp, err := readHealth(path, profileVIN(root))
		if err != nil {
			return nil, err
		}
		if err := add(path, "health/"+filepath.Base(path)); err != nil {
			return nil, err
		}
		files[len(files)-1].Status = "saved_health_snapshot"
		files[len(files)-1].Diagnostic = M{"capturedAt": stamp.Format("2006-01-02T15:04:05.999999999Z07:00"), "ecuEntries": len(arr(obj(snapshot["data"])["ecu"]))}
	}
	for _, group := range []struct {
		folder, dir       string
		selected, allowed []string
	}{
		{"gtse", filepath.Join(root, "data", "raw", "gtse"), selection.GTSE, gtseFiles(root)},
		{"gtsr", gtsrDirectory(root), selection.GTSR, gtsrNames(root)},
		{"j2534", filepath.Join(root, "recordings"), selection.Recording, recordings(root)},
	} {
		for _, name := range group.selected {
			found := false
			for _, candidate := range group.allowed {
				if candidate == name {
					found = true
					break
				}
			}
			if !found {
				return nil, fmt.Errorf("Файл не найден: %s", name)
			}
			if group.folder == "j2534" && name == active {
				return nil, fmt.Errorf("Сначала остановите запись: %s", name)
			}
			if err := add(filepath.Join(group.dir, name), group.folder+"/"+name); err != nil {
				return nil, err
			}
			if group.folder == "j2534" {
				if raw, err := readRecording(root, name); err == nil {
					if parsed, err := parseRecording(name, bytes.NewReader(raw)); err == nil {
						summary := parsed["summary"].(recordingSummary)
						for i := range files {
							if files[i].Name == "j2534/"+name {
								files[i].Status = "recording_summary"
								files[i].Diagnostic = M{"ended": summary.Ended, "bitmapConfirmed": summary.BitmapConfirmed, "timeouts": summary.Timeouts, "errors": summary.Errors, "samples": len(parsed["samples"].([]M))}
								if len(summary.Version) > 0 {
									files[i].Diagnostic["driverVersions"] = summary.Version
								}
							}
						}
					}
				}
			}

		}
	}
	if selection.Log && len(log) > 0 {
		lines := bytes.Split(bytes.TrimSpace(log), []byte{'\n'})
		start := max(0, len(lines)-200)
		payload := append(bytes.Join(lines[start:], []byte{'\n'}), '\n')
		size := int64(len(payload))
		if size > outingLimit-total {
			return nil, fmt.Errorf("Размер пакета с журналом превышает 64 МиБ")
		}
		files = append(files, outingFile{Name: "journal/latest-200.jsonl", Size: size, Kind: "journal", Status: "raw_not_evaluated", data: payload})
	}
	return files, nil
}

func makeOutingZIP(files []outingFile) ([]byte, error) { return makeOutingZIPWithMode(files, false) }
func makeOutingZIPWithMode(files []outingFile, anonymous bool) ([]byte, error) {
	var buf bytes.Buffer
	out := zip.NewWriter(&buf)
	manifest, err := out.Create("manifest.json")
	if err != nil {
		return nil, err
	}
	if err = json.NewEncoder(manifest).Encode(M{"format": "mytoyota-outing-v1", "version": appVersion, "privacy": map[bool]string{true: "curated_summary_no_vin", false: "raw_may_contain_vin"}[anonymous], "diagnosticStatusNote": "raw_not_evaluated = status not inferred from file presence", "files": files}); err != nil {
		return nil, err
	}
	for _, file := range files {
		entry, err := out.Create(file.Name)
		if err != nil {
			return nil, err
		}
		if file.path == "" {
			if _, err = entry.Write(file.data); err != nil {
				return nil, err
			}
			continue
		}
		input, err := os.Open(file.path)
		if err != nil {
			return nil, err
		}
		n, copyErr := io.Copy(entry, io.LimitReader(input, file.Size+1))
		input.Close()
		if copyErr != nil {
			return nil, copyErr
		}
		if n != file.Size {
			return nil, fmt.Errorf("Размер файла изменился: %s", file.Name)
		}
	}
	if err = out.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func saveDiagnosticTabs(root string, visible bool) error {
	dir := filepath.Join(root, "data")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	_, err := saveImport(dir, "ui-diagnostic-tabs.json", []byte(fmt.Sprintf("{\"visible\":%t}\n", visible)))
	return err
}

// Session IDs come from GTSE member paths, never from inferred proximity in time.
func enrichOutingFiles(files []outingFile, store *Store) {
	records := store.snapshot()["records"].([]Record)
	for i := range files {
		if files[i].Kind != "gtse" {
			continue
		}
		name := strings.TrimPrefix(files[i].Name, "gtse/")
		sessions := map[string]bool{}
		ecus := map[string]bool{}
		count := 0
		for _, r := range records {
			if !containsSource(r, name) {
				continue
			}
			if r.Session != "" {
				sessions[r.Session] = true
			}
			if r.Function != "DataList" {
				continue
			}
			count++
			if r.ECU["ecuId"] != nil {
				ecus[str(r.ECU["ecuId"])] = true
			}
		}
		ss := make([]string, 0, len(sessions))
		for x := range sessions {
			ss = append(ss, x)
		}
		sort.Strings(ss)
		ee := make([]string, 0, len(ecus))
		for x := range ecus {
			ee = append(ee, x)
		}
		sort.Strings(ee)
		files[i].Status = "saved_records_not_live"
		files[i].Diagnostic = M{"sessionIds": ss, "ecuIds": ee, "dataListRecords": count}
	}
}
