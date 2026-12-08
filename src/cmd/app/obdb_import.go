package main

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
)

const maxOBDbCommands = 20000

type obdbSignalset struct {
	Notice   string        `json:"notice"`
	Commands []obdbCommand `json:"commands"`
}

type obdbCommand struct {
	Header    string            `json:"hdr"`
	Response  string            `json:"rax"`
	Commands  map[string]string `json:"cmd"`
	Frequency json.Number       `json:"freq"`
	Signals   []obdbSignal      `json:"signals"`
}

type obdbSignal struct {
	ID     string          `json:"id"`
	Name   string          `json:"name"`
	Path   string          `json:"path"`
	Unit   string          `json:"unit"`
	Format json.RawMessage `json:"fmt"`
}

// importOBDbJSON reads the public OBDb v3 signalset shape as inert metadata.
// It never evaluates fmt expressions or adds a request to any live allowlist.
func importOBDbJSON(root string, input io.Reader, sourceURL, commit, license string) (int, error) {
	if err := validateSignalProvenance(sourceURL, commit, license); err != nil {
		return 0, err
	}
	var signalset obdbSignalset
	decoder := json.NewDecoder(io.LimitReader(input, 16<<20))
	decoder.UseNumber()
	if err := decoder.Decode(&signalset); err != nil {
		return 0, fmt.Errorf("Некорректный OBDb JSON: %w", err)
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		return 0, fmt.Errorf("После OBDb JSON обнаружены лишние данные")
	}
	if len(signalset.Commands) == 0 || len(signalset.Commands) > maxOBDbCommands {
		return 0, fmt.Errorf("В OBDb файле нет команд или их число превышает лимит")
	}
	result := loadSignalDefinitions(root)
	seen := make(map[string]struct{}, len(result.Definitions))
	for _, existing := range result.Definitions {
		seen[existing.SourceURL+"\x00"+existing.Commit+"\x00"+existing.ID] = struct{}{}
	}
	added := 0
	for _, command := range signalset.Commands {
		if len(command.Header) > 8 || len(command.Response) > 8 || len(command.Commands) == 0 || len(command.Signals) > 4096 {
			return 0, fmt.Errorf("Некорректная или слишком большая OBDb команда")
		}
		if !validOBDbCANID(command.Header) || !validOBDbCANID(command.Response) {
			return 0, fmt.Errorf("Некорректный CAN ID в OBDb команде")
		}
		frequency := strings.TrimSpace(command.Frequency.String())
		if frequency != "" {
			value, err := strconv.ParseFloat(frequency, 64)
			if err != nil || value < 0 || value > 1e6 {
				return 0, fmt.Errorf("Некорректная частота OBDb сигнала")
			}
		}
		for service, data := range command.Commands {
			service = strings.TrimSpace(service)
			data = strings.TrimSpace(data)
			if len(service) != 2 || len(data) == 0 || len(data) > 64 || len(data)%2 != 0 {
				return 0, fmt.Errorf("Некорректная OBDb команда/полезная нагрузка")
			}
			if _, err := hex.DecodeString(service + data); err != nil {
				return 0, fmt.Errorf("Некорректная HEX команда OBDb")
			}
			for _, signal := range command.Signals {
				if strings.TrimSpace(signal.ID) == "" || strings.TrimSpace(signal.Name) == "" || len(signal.ID) > 128 || len(signal.Name) > 512 || len(signal.Path) > 256 || len(signal.Unit) > 128 {
					return 0, fmt.Errorf("Некорректный сигнал в OBDb JSON")
				}
				format := strings.TrimSpace(string(signal.Format))
				if format != "" && !json.Valid(signal.Format) {
					return 0, fmt.Errorf("Некорректная формула/формат OBDb")
				}
				definition := signalDefinition{
					ID: signal.ID, Name: signal.Name, Unit: signal.Unit,
					Source: "imported-obdb-v3-json", SourceURL: sourceURL, Commit: commit, License: license,
					Vehicle: "Toyota Corolla Cross (OBDb)", Market: "unspecified",
					Confidence: "unverified", Status: "candidate",
					RequestID: strings.ToUpper(command.Header), ResponseID: strings.ToUpper(command.Response),
					Request: strings.ToUpper(service + " " + data), Frequency: frequency, Format: format,
					Notes: "OBDb v3 path=" + signal.Path + "; формат хранится как данные и не исполняется. Рынок, год, ECU калибровка и применимость к FAW MXGH10L-BHXJBC не подтверждены.",
				}
				key := definition.SourceURL + "\x00" + definition.Commit + "\x00" + definition.ID
				if _, duplicate := seen[key]; !duplicate {
					seen[key] = struct{}{}
					result.Definitions = append(result.Definitions, definition)
					added++
				}
			}
		}
	}
	if added > 0 {
		if err := saveSignalDefinitions(root, result); err != nil {
			return 0, err
		}
	}
	return added, nil
}

func validOBDbCANID(value string) bool {
	value = strings.TrimSpace(value)
	if value == "" || len(value) > 8 {
		return false
	}
	_, err := hex.DecodeString(strings.Repeat("0", len(value)%2) + value)
	return err == nil
}
