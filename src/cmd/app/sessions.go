package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const healthLimit = 16 << 20

var healthName = regexp.MustCompile(`^import-[0-9a-f]{64}\.json$`)

func healthImports(root string) []string {
	dir := filepath.Join(root, "data", "raw", "health")
	entries, _ := os.ReadDir(dir)
	paths := []string{}
	for _, e := range entries {
		if e.Type().IsRegular() && healthName.MatchString(e.Name()) {
			paths = append(paths, filepath.Join(dir, e.Name()))
		}
	}
	return paths
}

func parseHealth(b []byte, vin string) (M, time.Time, error) {
	snapshot, err := decode(b)
	if err != nil {
		return nil, time.Time{}, err
	}
	if snapshot["synthetic"] == true {
		return nil, time.Time{}, fmt.Errorf("Тестовый отчёт нельзя импортировать как Health Check автомобиля")
	}
	data := obj(snapshot["data"])
	captured, err := time.Parse(time.RFC3339Nano, str(data["pcTime"]))
	if err != nil {
		return nil, time.Time{}, fmt.Errorf("В Health Check отсутствует корректная отметка pcTime")
	}
	if vin == "" || str(data["vin"]) != vin {
		return nil, time.Time{}, fmt.Errorf("VIN Health Check не совпадает с профилем автомобиля")
	}
	if _, ok := data["ecu"].([]any); !ok {
		return nil, time.Time{}, fmt.Errorf("В Health Check отсутствует массив ECU")
	}
	return snapshot, captured, nil
}

func readHealth(path, vin string) (M, time.Time, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, time.Time{}, err
	}
	defer file.Close()
	raw, err := io.ReadAll(io.LimitReader(file, healthLimit+1))
	if err != nil {
		return nil, time.Time{}, err
	}
	if len(raw) > healthLimit {
		return nil, time.Time{}, fmt.Errorf("Размер Health Check превышает 16 МБ")
	}
	return parseHealth(raw, vin)
}

func profileVIN(root string) string {
	return str(obj(loadJSON(filepath.Join(root, "data", "catalog", "vehicle-profile.json")))["vin"])
}

func healthPath(root, name string) string {
	if name == "builtin" {
		return filepath.Join(root, "data", "catalog", "latest-health-check-cache.json")
	}
	if healthName.MatchString(name) {
		return filepath.Join(root, "data", "raw", "health", name)
	}
	return ""
}

func sessionSources(root string) []M {
	entries := []M{}
	sources := []struct {
		kind  string
		names []string
	}{{"GTSR", gtsrNames(root)}, {"J2534", recordings(root)}}
	for _, source := range sources {
		for _, name := range source.names {
			item := M{"kind": source.kind, "name": name}
			stamp, layout := strings.TrimSuffix(name, ".gtsr"), "20060102150405"
			if source.kind == "J2534" {
				stamp, layout = strings.TrimSuffix(name, "-obd.jsonl"), "20060102-150405.000"
			}
			if source.kind == "GTSR" && len(stamp) == 17 {
				stamp = stamp[:14] + "." + stamp[14:]
				layout += ".000"
			}
			if captured, err := time.Parse(layout, stamp); err == nil {
				item["time"] = captured.Format("2006-01-02 15:04:05.000") + " · имя файла"
			}
			entries = append(entries, item)
		}
	}
	paths := append([]string{healthPath(root, "builtin")}, healthImports(root)...)
	vin := profileVIN(root)
	for index, path := range paths {
		snapshot, stamp, err := readHealth(path, vin)
		if err != nil {
			continue
		}
		name := filepath.Base(path)
		id := name
		if index == 0 {
			id = "builtin"
		}
		entries = append(entries, M{"kind": "Health Check", "name": name, "id": id, "time": stamp, "ecuCount": len(arr(obj(snapshot["data"])["ecu"]))})
	}
	return entries
}

func compareSignals(left, right Record) []M {
	out := []M{}
	if left.VIN == "" || left.VIN != right.VIN || left.Function != "DataList" || right.Function != "DataList" {
		return out
	}
	for _, field := range []string{"ecuId", "ecuName", "busId", "dbIndex"} {
		if fmt.Sprint(left.ECU[field]) != fmt.Sprint(right.ECU[field]) {
			return out
		}
	}
	if str(left.ECU["ecuName"]) == "" {
		return out
	}
	key := func(signal M) string {
		return fmt.Sprintf("%v\x00%v\x00%v", signal["signalId"], signal["signalName"], signal["unitName"])
	}
	other := map[string]bool{}
	for _, v := range arr(right.Data["signalInfoList"]) {
		other[key(obj(v))] = true
	}
	for _, v := range arr(left.Data["signalInfoList"]) {
		signal := obj(v)
		if signal["signalId"] != nil && strings.TrimSpace(str(signal["signalName"])) != "" && other[key(signal)] {
			out = append(out, M{"id": signal["signalId"], "name": signal["signalName"], "unit": signal["unitName"]})
		}
	}
	return out
}

func (s *Store) signalIndex() []M {
	s.mu.RLock()
	defer s.mu.RUnlock()
	index := []M{}
	for _, record := range s.Records {
		if record.Function != "DataList" {
			continue
		}
		for _, raw := range arr(record.Data["signalInfoList"]) {
			signal := obj(raw)
			if signal["signalId"] == nil {
				continue
			}
			index = append(index, M{"record": record.ID, "ecu": record.ECU["ecuName"], "source": record.Source,
				"id": signal["signalId"], "name": signal["signalName"], "unit": signal["unitName"]})
		}
	}
	return index
}
