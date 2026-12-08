package main

import (
	"fmt"
	"strings"
	"time"
)

type scanDTC struct {
	Code        string `json:"code"`
	Status      string `json:"status"`
	FreezeFrame M      `json:"freezeFrame,omitempty"`
}
type scanECU struct {
	Name        string     `json:"name"`
	State       string     `json:"state"`
	Calibration string     `json:"calibration,omitempty"`
	LatencyMs   *int       `json:"latencyMs"`
	DTCs        *[]scanDTC `json:"dtcs"`
	Data        M          `json:"data,omitempty"`
}
type healthSimulation struct {
	Source    string         `json:"source"`
	Synthetic bool           `json:"synthetic"`
	Scenario  string         `json:"scenario"`
	CreatedAt string         `json:"createdAt"`
	ECUs      []scanECU      `json:"ecus"`
	Totals    map[string]int `json:"totals"`
}

// The simulator shares the local catalog's names. Every diagnostic value is a fixture.
func simulateHealth(catalog M, scenario string) (healthSimulation, error) {
	report := healthSimulation{
		Source: "offline_health_check_simulator", Synthetic: true, Scenario: scenario,
		CreatedAt: time.Now().Format(time.RFC3339Nano), ECUs: []scanECU{},
		Totals: map[string]int{"answered": 0, "timeout": 0, "unsupported": 0, "error": 0, "dtcs": 0},
	}
	if scenario != "all" && scenario != "mixed" {
		return report, fmt.Errorf("Неизвестный сценарий симулятора")
	}
	seen := map[string]bool{}
	for _, item := range arr(catalog["ecus"]) {
		name := strings.TrimSpace(str(obj(item)["name"]))
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		i := len(report.ECUs)
		latency := 18 + (i*7)%34
		dtcs := []scanDTC{}
		ecu := scanECU{Name: name, State: "answered", Calibration: fmt.Sprintf("SIM-%03d", i+1), LatencyMs: &latency, DTCs: &dtcs}
		if scenario == "mixed" {
			switch i % 11 {
			case 4:
				ecu = scanECU{Name: name, State: "timeout"}
			case 7:
				ecu = scanECU{Name: name, State: "unsupported"}
			case 10:
				ecu = scanECU{Name: name, State: "error"}
			default:
				if name == "Engine" {
					dtcs = append(dtcs, scanDTC{Code: "SIM-DTC-001", Status: "fixture_active", FreezeFrame: M{"engineSpeedRPM": 840, "coolantC": 65}})
				}
			}
		}
		if ecu.State == "answered" {
			switch name {
			case "Engine":
				ecu.Data = M{"engineSpeedRPM": 840, "coolantC": 65}
			case "HV Battery":
				cells := make([]M, 60)
				for i := range cells {
					cells[i] = M{"cell": i + 1, "voltageV": float64(366+i%3) / 100, "resistanceMilliOhm": float64(14+i%3) / 10}
				}
				ecu.Data = M{"totalVoltageV": 220.2, "temperaturesC": []int{24, 25, 24, 25, 24, 24}, "stateOfChargePct": 54, "cells": cells}
			case "Hybrid Control":
				ecu.Data = M{"vehicleSpeedKph": 0, "hvCurrentA": 1.2}
			case "Motor Generator":
				ecu.Data = M{"rpm": 0, "inverterTemperatureC": 27}
			case "Brake/EPB":
				ecu.Data = M{"vehicleSpeedKph": 0, "parkingBrakeActive": true}
			case "Tire Pressure Monitor":
				ecu.Data = M{"sensorPressureKPa": []int{230, 231, 229, 230}}
			case "Front Radar Sensor", "Front Recognition Camera":
				ecu.Data = M{"fixtureCommunication": true}
			default:
				ecu.Data = M{"fixtureResponse": "communication_ok"}
			}
			report.Totals["dtcs"] += len(dtcs)
		}
		report.Totals[ecu.State]++
		report.ECUs = append(report.ECUs, ecu)
	}
	if len(report.ECUs) == 0 {
		return report, fmt.Errorf("Каталог ECU отсутствует или пуст")
	}
	return report, nil
}
