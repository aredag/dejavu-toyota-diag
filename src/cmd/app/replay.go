package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const replayLimit = 32 << 20

func recordings(root string) []string {
	entries, _ := os.ReadDir(filepath.Join(root, "recordings"))
	names := []string{}
	for _, entry := range entries {
		if entry.Type().IsRegular() && strings.HasSuffix(entry.Name(), "-obd.jsonl") {
			names = append(names, entry.Name())
		}
	}
	return names
}

func replay(root, name string) (M, error) {
	raw, err := readRecording(root, name)
	if err != nil {
		return nil, err
	}
	return parseRecording(name, bytes.NewReader(raw))
}
func readRecording(root, name string) ([]byte, error) {
	found := false
	for _, candidate := range recordings(root) {
		if name == candidate {
			found = true
			break
		}
	}
	if !found {
		return nil, fmt.Errorf("Запись не найдена")
	}
	path := filepath.Join(root, "recordings", name)
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > replayLimit {
		return nil, fmt.Errorf("Для воспроизведения нужен обычный файл до 32 МБ")
	}
	return io.ReadAll(io.LimitReader(file, info.Size()))
}

func parseRecording(name string, reader io.Reader) (M, error) {
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 4096), 1<<20)
	samples := []M{}
	rawSamples := []M{}
	skipped := 0
	summary := recordingSummary{Steps: map[string]M{}}
	for scanner.Scan() {
		var sample M
		if json.Unmarshal(scanner.Bytes(), &sample) != nil {
			skipped++
			continue
		}
		summary.add(sample)
		if str(sample["event"]) != "sample" {
			continue
		}
		_, timeErr := time.Parse(time.RFC3339Nano, str(sample["time"]))
		if raw := str(sample["rawHex"]); raw != "" && timeErr == nil && str(sample["name"]) != "" {
			rawSamples = append(rawSamples, M{"time": sample["time"], "name": sample["name"], "pid": sample["pid"], "rawHex": raw, "source": sample["source"]})
			continue
		}
		if _, ok := sample["value"].(float64); !ok || timeErr != nil || str(sample["name"]) == "" {
			skipped++
			continue
		}
		samples = append(samples, M{"time": sample["time"], "name": sample["name"], "unit": str(sample["unit"]), "value": sample["value"]})
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if summary.Replies > 0 {
		mean := summary.latencyTotal / float64(summary.Replies)
		summary.AverageLatencyMs = &mean
	}
	summary.PIDCoverage = summary.coverage()
	return M{"name": name, "source": "J2534 recording", "samples": samples, "rawSamples": rawSamples, "skipped": skipped, "summary": summary}, nil
}
