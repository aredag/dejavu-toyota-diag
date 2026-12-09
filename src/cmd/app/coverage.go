package main

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"mytoyota/internal/ecumap"
)

func (s *Store) coverage(reportName, healthName string, includeSignals bool, gtseSource string) (M, error) {
	health := healthCache(s.Root)
	if healthName != "" {
		path := healthPath(s.Root, healthName)
		if path == "" {
			return nil, fmt.Errorf("Неизвестный снимок Health Check")
		}
		selected, _, err := readHealth(path, profileVIN(s.Root))
		if err != nil {
			return nil, err
		}
		health = M{"cache": selected, "path": path}
	}
	data := obj(obj(health["cache"])["data"])
	ecus := []M{}
	linked := 0
	presentNames := map[string]bool{}
	snapshot := s.snapshot()
	records := snapshot["records"].([]Record)
	for _, item := range arr(data["ecu"]) {
		e := obj(item)
		info := obj(e["ecuInfo"])
		connected, known := info["hasConnected"].(bool)
		if known && connected {
			linked++
		}
		name := str(info["ecuName"])
		presentNames[name] = true
		captures := 0
		var sources []Record
		for _, record := range records {
			if (gtseSource == "" || containsSource(record, gtseSource)) && record.VIN == str(data["vin"]) && record.Function == "DataList" && name != "" && record.ECU["ecuId"] != nil && record.ECU["ecuId"] == info["ecuId"] && record.ECU["ecuName"] == name {
				captures++
				if includeSignals {
					sources = append(sources, record)
				}
			}
		}
		var dtc any
		if connected {
			if list, ok := obj(e["dtc"])["dtcList"].([]any); ok {
				dtc = len(list)
			}
		}
		ids := []string{}
		for _, entry := range arr(obj(e["cid"])["cidList"]) {
			if id := str(obj(entry)["data"]); id != "" {
				ids = append(ids, id)
			}
		}
		row := M{"name": name, "id": info["ecuId"], "bus": info["busId"], "connected": info["hasConnected"], "calibrations": ids, "dtc": dtc, "dataLists": captures}
		if captures > 0 {
			row["signalEvidence"] = "local_gtse_archive"
		}
		if includeSignals {
			row["signals"] = recordedSignals(sources)
		}
		ecus = append(ecus, row)
	}
	// The board is also useful on a clean Portable install. Seed missing
	// entries from the sanitized, offline route catalog; this is catalog
	// availability only and must never be represented as a vehicle response.
	seenIDs := map[string]bool{}
	for _, ecu := range ecus {
		seenIDs[fmt.Sprint(ecu["id"])] = true
	}
	for _, route := range ecumap.Routes() {
		key := fmt.Sprint(route.ID)
		if seenIDs[key] {
			continue
		}
		ecus = append(ecus, M{"name": route.Name, "id": route.ID, "bus": nil, "connected": nil, "calibrations": route.Calibrations, "dtc": nil, "dataLists": 0, "catalogOnly": true})
	}
	observed := []M{}
	if reportName != "" {
		logs, err := loadGTSR(s.Root, reportName)
		if err != nil {
			return nil, err
		}
		counts := map[string]int{}
		dids := map[string]map[string]bool{}
		for _, log := range logs {
			for addr, count := range log.ResponseAddresses {
				counts[addr] += count
			}
			for addr, list := range log.AddressDIDs {
				if dids[addr] == nil {
					dids[addr] = map[string]bool{}
				}
				for did := range list {
					dids[addr][did] = true
				}
			}
		}
		for addr, n := range counts {
			values := []string{}
			for did := range dids[addr] {
				values = append(values, did)
			}
			sort.Strings(values)
			observed = append(observed, M{"address": addr, "responses": n, "dids": values})
		}
		sort.Slice(observed, func(i, j int) bool { return str(observed[i]["address"]) < str(observed[j]["address"]) })
	}
	missing := []string{}
	catalog := obj(obj(snapshot["catalog"])["ecu-catalog"])
	for _, item := range arr(catalog["ecus"]) {
		name := str(obj(item)["name"])
		if name != "" && !presentNames[name] {
			missing = append(missing, name)
		}
	}
	sort.Strings(missing)
	profile := loadJSON(filepath.Join(s.Root, "data", "catalog", "vehicle-profile.json"))
	return M{"missingFromSnapshot": missing, "ecus": ecus, "connected": linked, "time": data["pcTime"], "healthPath": health["path"], "addresses": observed, "catalogSource": ecumap.Source, "vehicleProfile": profile, "routeProfileMatches": routeProfileMatches(s.Root)}, nil
}

func routeProfileMatches(root string) bool {
	profile := obj(loadJSON(filepath.Join(root, "data", "catalog", "vehicle-profile.json")))
	return strings.EqualFold(str(profile["manufacturer"]), "FAW Toyota") &&
		strings.EqualFold(str(profile["model"]), "Corolla Cross Hybrid") &&
		str(profile["modelYear"]) == "2026" &&
		strings.EqualFold(str(profile["modelFamily"]), "MXGH10L-BHXJBC") &&
		strings.EqualFold(str(profile["engine"]), "M20G-FXS") &&
		strings.EqualFold(str(profile["market"]), "China")
}

func recordedSignals(sources []Record) []M {
	type signalKey struct{ id, name, unit string }
	counts := map[signalKey]int{}
	for _, record := range sources {
		points := map[string]int{}
		for _, item := range arr(record.Data["signalDataList"]) {
			signal := obj(item)
			for _, point := range arr(signal["dataList"]) {
				if strings.TrimSpace(str(obj(point)["data"])) != "" {
					points[str(signal["signalId"])]++
				}
			}
		}
		for _, item := range arr(record.Data["signalInfoList"]) {
			signal := obj(item)
			key := signalKey{str(signal["signalId"]), str(signal["signalName"]), str(signal["unitName"])}
			if key.id != "" && key.name != "" {
				counts[key] += points[key.id]
			}
		}
	}
	rows := make([]M, 0, len(counts))
	for key, count := range counts {
		rows = append(rows, M{"id": key.id, "name": key.name, "unit": key.unit, "points": count})
	}
	sort.Slice(rows, func(i, j int) bool {
		a, b := rows[i], rows[j]
		if a["name"] != b["name"] {
			return str(a["name"]) < str(b["name"])
		}
		if a["id"] != b["id"] {
			return str(a["id"]) < str(b["id"])
		}
		return str(a["unit"]) < str(b["unit"])
	})
	return rows
}

func containsSource(record Record, name string) bool {
	if record.Source == name {
		return true
	}
	for _, source := range record.Sources {
		if source == name {
			return true
		}
	}
	return false
}
