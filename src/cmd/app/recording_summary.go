package main

import "fmt"

type recordingSummary struct {
	StartedAt               string       `json:"startedAt"`
	LastAt                  string       `json:"lastAt"`
	LastPhase               string       `json:"lastPhase"`
	StopReason              string       `json:"stopReason"`
	LastError               string       `json:"lastError"`
	Ended                   bool         `json:"ended"`
	Attempts                int          `json:"attempts"`
	Reconnects              int          `json:"reconnects"`
	Timeouts                int          `json:"timeouts"`
	Replies                 int          `json:"replies"`
	Errors                  int          `json:"errors"`
	AverageLatencyMs        *float64     `json:"averageLatencyMs"`
	BitmapConfirmed         bool         `json:"bitmapConfirmed"`
	Steps                   map[string]M `json:"steps"`
	AdvertisedPIDs          []string     `json:"advertisedPids"`
	EnabledPIDs             []string     `json:"enabledPids"`
	PIDCoverage             []M          `json:"pidCoverage"`
	Version                 M            `json:"version"`
	Probe                   M            `json:"probe"`
	CandidateResults        []M          `json:"candidateResults"`
	ToyotaFrames            []M          `json:"toyotaFrames"`
	DriverPath              string       `json:"driverPath"`
	AdapterConnectionType   string       `json:"adapterConnectionType"`
	AdapterConnectionSource string       `json:"adapterConnectionSource"`
	samplesByPID            map[string]int
	timeoutsByPID           map[string]int
	latencyTotal            float64
}

func (summary *recordingSummary) add(event M) {
	if stamp := str(event["time"]); stamp != "" {
		if summary.StartedAt == "" {
			summary.StartedAt = stamp
		}
		summary.LastAt = stamp
	}
	switch str(event["event"]) {
	case "connection":
		switch str(event["message"]) {
		case "Worker started":
			summary.Attempts++
			summary.Ended = false
			summary.LastPhase = "Worker started"
			summary.BitmapConfirmed = false
			summary.Steps = map[string]M{}
			summary.AdvertisedPIDs = nil
			summary.EnabledPIDs = nil
			summary.samplesByPID = map[string]int{}
			summary.timeoutsByPID = map[string]int{}
			summary.Version = nil
		case "Worker exited":
			summary.Ended = true
			if summary.LastError == "" {
				summary.LastError = str(event["error"])
			}
		}
	case "status":
		if operation := str(event["operation"]); operation != "" {
			summary.Steps[operation] = M{"code": event["code"], "message": event["message"]}
			summary.LastPhase = operation
		}
	case "recording_end":
		summary.StopReason = str(event["reason"])
	case "recording_context":
		summary.Probe = obj(event["probe"])
		summary.DriverPath = str(event["driverPath"])
		summary.AdapterConnectionType = str(event["adapterConnectionType"])
		summary.AdapterConnectionSource = str(event["adapterConnectionSource"])
	case "ecu_candidate":
		if len(summary.CandidateResults) < 100 {
			summary.CandidateResults = append(summary.CandidateResults, event)
		}
	case "toyota_frame":
		if len(summary.ToyotaFrames) < 500 {
			summary.ToyotaFrames = append(summary.ToyotaFrames, event)
		}
	case "version":
		summary.Version = M{"api": event["api"], "dll": event["dll"], "firmware": event["firmware"]}
	case "sample":
		if summary.samplesByPID == nil {
			summary.samplesByPID = map[string]int{}
		}
		if value, ok := event["pid"].(float64); ok && value > 0 && value <= 255 {
			summary.samplesByPID[fmt.Sprintf("%02X", int(value))]++
		}
	case "ready":
		summary.AdvertisedPIDs = pidStrings(event["advertisedPIDs"])
		summary.EnabledPIDs = pidStrings(event["enabledPIDs"])
		summary.BitmapConfirmed = true
		summary.LastPhase = "OBD bitmap"
	case "timing":
		if value, ok := event["latencyMs"].(float64); ok && value >= 0 {
			summary.Replies++
			summary.latencyTotal += value
		}
	case "timeout":
		summary.Timeouts++
		if summary.timeoutsByPID == nil {
			summary.timeoutsByPID = map[string]int{}
		}
		if value, ok := event["pid"].(float64); ok && value > 0 && value <= 255 {
			summary.timeoutsByPID[fmt.Sprintf("%02X", int(value))]++
		}
		if num(event["pid"]) == 0 && !summary.BitmapConfirmed {
			summary.LastPhase = "OBD bitmap timeout"
		}
	case "reconnect":
		summary.Reconnects++
	case "error":
		summary.Errors++
		summary.LastError = str(event["message"])
	}
}

func pidStrings(value any) []string {
	if _, ok := value.([]any); !ok {
		return nil
	}
	pids := []string{}
	for _, item := range arr(value) {
		pids = append(pids, str(item))
	}
	return pids
}

func (summary *recordingSummary) coverage() []M {
	rows := []M{}
	if summary.AdvertisedPIDs == nil {
		return rows
	}
	advertised, enabled := map[string]bool{}, map[string]bool{}
	for _, pid := range summary.AdvertisedPIDs {
		advertised[pid] = true
	}
	for _, pid := range summary.EnabledPIDs {
		enabled[pid] = true
	}
	for pid := 1; pid <= 32; pid++ {
		id := fmt.Sprintf("%02X", pid)
		status := "not_advertised"
		switch {
		case summary.samplesByPID[id] > 0:
			status = "value"
		case summary.timeoutsByPID[id] > 0:
			status = "no_reply"
		case enabled[id]:
			status = "no_value"
		case advertised[id]:
			status = "not_polled"
		}
		if pid == 32 && advertised[id] {
			status = "next_bitmap_available"
		}
		rows = append(rows, M{"pid": id, "status": status, "samples": summary.samplesByPID[id], "timeouts": summary.timeoutsByPID[id]})
	}
	return rows
}
