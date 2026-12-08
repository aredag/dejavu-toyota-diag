package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type signalDefinitions struct {
	Version     int                `json:"version"`
	Definitions []signalDefinition `json:"definitions"`
}

type signalDefinition struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Unit       string `json:"unit,omitempty"`
	Source     string `json:"source"`
	SourceURL  string `json:"sourceUrl,omitempty"`
	Commit     string `json:"commit,omitempty"`
	License    string `json:"license,omitempty"`
	Vehicle    string `json:"vehicle,omitempty"`
	Market     string `json:"market,omitempty"`
	ModelYear  string `json:"modelYear,omitempty"`
	Engine     string `json:"engine,omitempty"`
	Confidence string `json:"confidence"`
	Status     string `json:"status"`
	RawBytes   string `json:"rawBytes,omitempty"`
	Formula    string `json:"formula,omitempty"`
	Notes      string `json:"notes,omitempty"`
	RequestID  string `json:"requestId,omitempty"`
	ResponseID string `json:"responseId,omitempty"`
	Request    string `json:"request,omitempty"`
	Frequency  string `json:"frequency,omitempty"`
	Format     string `json:"format,omitempty"`
}

func signalDefinitionPath(root string) string {
	return filepath.Join(root, "data", "catalog", "signal-definitions.json")
}

func loadSignalDefinitions(root string) signalDefinitions {
	var result signalDefinitions
	data, err := os.ReadFile(signalDefinitionPath(root))
	if err == nil && json.Unmarshal(data, &result) == nil {
		if result.Version == 0 {
			result.Version = 1
		}
		return result
	}
	result.Version = 1
	return result
}

func saveSignalDefinitions(root string, result signalDefinitions) error {
	if result.Version == 0 {
		result.Version = 1
	}
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(signalDefinitionPath(root))
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	tmp := signalDefinitionPath(root) + ".tmp"
	if err := os.WriteFile(tmp, data, 0600); err != nil {
		return err
	}
	return os.Rename(tmp, signalDefinitionPath(root))
}

func importOBDbCSV(root string, input io.Reader, sourceURL, commit, license string) (int, error) {
	if err := validateSignalProvenance(sourceURL, commit, license); err != nil {
		return 0, err
	}
	reader := csv.NewReader(input)
	reader.FieldsPerRecord = -1
	header, err := reader.Read()
	if err != nil {
		return 0, err
	}
	columns := make(map[string]int, len(header))
	for i, column := range header {
		columns[strings.ToLower(strings.TrimSpace(column))] = i
	}
	field := func(row []string, names ...string) string {
		for _, name := range names {
			if at, ok := columns[name]; ok && at < len(row) {
				return strings.TrimSpace(row[at])
			}
		}
		return ""
	}
	result := loadSignalDefinitions(root)
	added := 0
	for {
		row, readErr := reader.Read()
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return added, readErr
		}
		name := field(row, "name", "signal", "title")
		id := field(row, "id", "pid", "did", "command")
		if name == "" || id == "" {
			continue
		}
		if len(name) > 512 || len(id) > 128 || len(row) > 128 {
			return added, fmt.Errorf("Строка сигнала превышает допустимую длину")
		}
		definition := signalDefinition{
			ID: id, Name: name, Unit: field(row, "unit", "units"), Source: "imported-obdb-csv",
			SourceURL: sourceURL, Commit: commit, License: license,
			Vehicle: field(row, "vehicle", "model"), Market: field(row, "market", "region"),
			ModelYear: field(row, "year", "model_year", "model year"), Engine: field(row, "engine"),
			Confidence: "unverified", Status: "candidate",
			RawBytes: field(row, "bytes", "raw_bytes"), Formula: field(row, "formula", "scaling"),
			Notes: "Импортированный сигнал является кандидатом. Применимость к FAW MXGH10L-BHXJBC не подтверждена.",
		}
		duplicate := false
		for _, existing := range result.Definitions {
			if existing.SourceURL == definition.SourceURL && existing.Commit == definition.Commit && existing.ID == definition.ID {
				duplicate = true
				break
			}
		}
		if !duplicate {
			result.Definitions = append(result.Definitions, definition)
			added++
		}
	}
	if added > 0 {
		if err := saveSignalDefinitions(root, result); err != nil {
			return 0, err
		}
	}
	return added, nil
}

func validateSignalProvenance(sourceURL, commit, license string) error {
	if strings.TrimSpace(sourceURL) == "" || strings.TrimSpace(commit) == "" || strings.TrimSpace(license) == "" {
		return fmt.Errorf("Укажите URL источника, commit и лицензию")
	}
	if len(sourceURL) > 2048 || len(commit) > 128 || len(license) > 256 || !(strings.HasPrefix(sourceURL, "https://") || strings.HasPrefix(sourceURL, "http://")) {
		return fmt.Errorf("Некорректные метаданные источника")
	}
	return nil
}
