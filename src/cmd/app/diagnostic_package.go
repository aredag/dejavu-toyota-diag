package main

import (
	"runtime"
	"time"
)

func diagnosticPackage(root string, diag *DiagnosticLog, link *Link, includeLog bool) M {
	view := link.view()
	counts := map[string]int{}
	var count, sum, max float64
	for _, event := range view["events"].([]M) {
		name := str(event["event"])
		counts[name]++
		if name == "timing" {
			delay := num(event["latencyMs"])
			count++
			sum += delay
			if delay > max {
				max = delay
			}
		}
	}
	var average any
	if count > 0 {
		average = sum / count
	}
	journal := diag.view()
	entries := journal["entries"].([]M)
	if !includeLog {
		safe := make([]M, 0, len(entries))
		for _, e := range entries {
			safe = append(safe, M{"level": e["level"], "component": e["component"], "code": e["code"], "time": e["time"]})
		}
		journal = M{"path": journal["path"], "entries": safe}
	}
	return M{
		"version": appVersion, "created": time.Now().Format(time.RFC3339Nano), "os": runtime.GOOS, "architecture": runtime.GOARCH,
		"rawSessionFilesIncluded": false, "fullLogIncluded": includeLog, "drivers": registeredDrivers(), "selectedDriver": view["driver"],
		"connection": M{"state": view["state"], "mode": view["mode"], "counts": counts, "recentEventWindow": 500,
			"latency": M{"count": count, "meanMs": average, "maxMs": max}},
		"journal": journal,
	}
}
