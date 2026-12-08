package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

// anonymousOutingFiles emits an allowlisted summary, never copied archives, free text,
// VINs or original filenames. It is deliberately not an importable replacement for raw data.
func anonymousOutingFiles(root string, selection outingSelection, store *Store) ([]outingFile, error) {
	if selection.Log {
		return nil, fmt.Errorf("Обезличенная сводка не включает текстовый журнал. Снимите галочку журнала.")
	}
	files := []outingFile{}
	total := 0
	add := func(name, kind string, v any) error {
		data, err := json.MarshalIndent(v, "", "  ")
		if err != nil {
			return err
		}
		total += len(data)
		if total > outingLimit {
			return fmt.Errorf("Обезличенная сводка превышает 64 МиБ")
		}
		files = append(files, outingFile{Name: name, Size: int64(len(data)), Kind: kind, Status: "curated_summary", data: data})
		return nil
	}
	if selection.Health != "" {
		snap, stamp, err := readHealth(healthPath(root, selection.Health), profileVIN(root))
		if err != nil {
			return nil, err
		}
		data := obj(snap["data"])
		rows := []M{}
		for _, item := range arr(data["ecu"]) {
			info := obj(obj(item)["ecuInfo"])
			id, ok := info["ecuId"].(float64)
			if !ok || id < 0 || id > 65535 || math.Trunc(id) != id {
				continue
			}
			connected, known := info["hasConnected"].(bool)
			entry := M{"ecuId": int(id), "connectionKnown": known}
			if known {
				entry["connected"] = connected
			}
			rows = append(rows, entry)
		}
		if err := add("summary/health-001.json", "health", M{"source": "Health Check", "capturedAt": stamp.Format(time.RFC3339Nano), "ecus": rows, "rawIncluded": false}); err != nil {
			return nil, err
		}
	}
	snap := store.snapshot()
	records := snap["records"].([]Record)
	for i, name := range selection.GTSE {
		counts := map[int]int{}
		for _, record := range records {
			if !containsSource(record, name) || record.Function != "DataList" {
				continue
			}
			id, ok := record.ECU["ecuId"].(float64)
			if ok && id >= 0 && id <= 65535 && math.Trunc(id) == id {
				counts[int(id)]++
			}
		}
		ids := make([]int, 0, len(counts))
		for id := range counts {
			ids = append(ids, id)
		}
		sort.Ints(ids)
		ecus := []M{}
		for _, id := range ids {
			ecus = append(ecus, M{"ecuId": id, "dataListRecords": counts[id]})
		}
		if err := add(fmt.Sprintf("summary/gtse-%03d.json", i+1), "gtse", M{"source": "GTSE", "ecus": ecus, "rawIncluded": false}); err != nil {
			return nil, err
		}
	}
	for i, name := range selection.GTSR {
		logs, err := loadGTSR(root, name)
		if err != nil {
			return nil, err
		}
		rows, replies, errors := 0, 0, 0
		for _, l := range logs {
			rows += l.Rows
			replies += l.ResponseCount
			for code, n := range l.Status {
				if len(code) >= 4 && code[:4] == "ERR_" {
					errors += n
				}
			}
		}
		if err := add(fmt.Sprintf("summary/gtsr-%03d.json", i+1), "gtsr", M{"source": "GTSR", "communicationLogs": len(logs), "rows": rows, "observedPositiveReplies": replies, "errorStatuses": errors, "rawIncluded": false}); err != nil {
			return nil, err
		}
	}
	allowed := map[string]string{"Coolant temperature": "°C", "Engine speed": "rpm", "Vehicle speed": "km/h", "Throttle position": "%", "Calculated engine load": "%", "Intake air temperature": "°C", "Mass air flow": "g/s", "Engine run time": "s", "Intake manifold pressure": "kPa"}
	for i, name := range selection.Recording {
		raw, err := readRecording(root, name)
		if err != nil {
			return nil, err
		}
		parsed, err := parseRecording(name, bytes.NewReader(raw))
		if err != nil {
			return nil, err
		}
		summary := parsed["summary"].(recordingSummary)
		samples := []M{}
		for _, v := range parsed["samples"].([]M) {
			unit, ok := allowed[str(v["name"])]
			if !ok {
				continue
			}
			stamp, err := time.Parse(time.RFC3339Nano, str(v["time"]))
			value, valid := v["value"].(float64)
			if err != nil || !valid || math.IsNaN(value) || math.IsInf(value, 0) {
				continue
			}
			samples = append(samples, M{"time": stamp.Format(time.RFC3339Nano), "name": str(v["name"]), "value": value, "unit": unit})
			if len(samples) > 100000 {
				return nil, fmt.Errorf("Слишком много измерений для сводки")
			}
		}
		if err := add(fmt.Sprintf("summary/j2534-%03d.json", i+1), "j2534", M{"source": "J2534", "status": M{"ended": summary.Ended, "bitmapConfirmed": summary.BitmapConfirmed, "timeouts": summary.Timeouts, "errors": summary.Errors}, "samples": samples, "rawIncluded": false}); err != nil {
			return nil, err
		}
	}
	// Defense in depth for the configured VIN; all output fields are already allowlisted.
	vin := strings.ToUpper(profileVIN(root))
	if vin != "" {
		for _, file := range files {
			if strings.Contains(strings.ToUpper(file.Name), vin) || bytes.Contains(bytes.ToUpper(file.data), []byte(vin)) {
				return nil, fmt.Errorf("Не удалось исключить VIN из сводки")
			}
		}
	}
	return files, nil
}
