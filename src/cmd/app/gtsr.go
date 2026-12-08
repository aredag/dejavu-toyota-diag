package main

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

const maxGTSR = 32 << 20
const maxGTSRExpanded = 96 << 20

var transportStatus = regexp.MustCompile("^[0-9.]+s\\s+[0-9]+:([A-Z_]+)")
var iso15765Data = regexp.MustCompile(`ISO15765\. Actual data (\d+) of (\d+) bytes\. RxS=0x([0-9A-Fa-f]+)`)
var didRequest = regexp.MustCompile("^\\\\__\\s+(?:[0-9A-Fa-f]{2} ){4}22 [0-9A-Fa-f]{2} [0-9A-Fa-f]{2}$")

type responseFilter func(address, stamp string) bool

type reportMember struct {
	FilteredResponses int                        `json:"filteredResponses"`
	FirstClock        string                     `json:"firstClock"`
	LastClock         string                     `json:"lastClock"`
	Responses         []M                        `json:"responses"`
	ResponseAddresses map[string]int             `json:"responseAddresses"`
	AddressDIDs       map[string]map[string]bool `json:"addressDids"`
	ResponseCount     int                        `json:"responseCount"`
	Name              string                     `json:"name"`
	Rows              int                        `json:"rows"`
	Status            map[string]int             `json:"status"`
	Events            []M                        `json:"events"`
	Omitted           int                        `json:"omitted"`
}

func inspectGTSR(data []byte) ([]reportMember, error) {
	return inspectGTSRFiltered(data, nil)
}

func inspectGTSRFiltered(data []byte, filter responseFilter) ([]reportMember, error) {
	archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, err
	}
	reports := []reportMember{}
	remaining := uint64(maxGTSRExpanded)
	hasActivity := false
	hasErrorReport := false
	for _, member := range archive.File {
		name := filepath.Base(member.Name)
		if strings.HasPrefix(name, "err_") && strings.HasSuffix(name, ".log") && !member.FileInfo().IsDir() && member.UncompressedSize64 <= 1<<20 {
			stream, err := member.Open()
			if err != nil {
				return nil, err
			}
			raw, err := io.ReadAll(io.LimitReader(stream, 1<<20))
			stream.Close()
			if err != nil {
				return nil, err
			}
			var errorReport M
			if json.Unmarshal(bytes.TrimPrefix(raw, []byte{0xef, 0xbb, 0xbf}), &errorReport) == nil && len(obj(obj(errorReport["body"])["errorInfo"])) > 0 {
				hasErrorReport = true
			}
		}
		if name == "activityreport.json" && !member.FileInfo().IsDir() && member.UncompressedSize64 <= 8<<20 {
			stream, err := member.Open()
			if err != nil {
				return nil, err
			}
			raw, err := io.ReadAll(io.LimitReader(stream, 8<<20))
			stream.Close()
			if err != nil {
				return nil, err
			}
			for _, line := range bytes.Split(bytes.TrimPrefix(raw, []byte{0xef, 0xbb, 0xbf}), []byte{'\n'}) {
				var event map[string]any
				if json.Unmarshal(line, &event) == nil && event["time"] != nil {
					hasActivity = true
					break
				}
			}
		}
		if !strings.HasPrefix(name, "com_") || !strings.HasSuffix(name, ".log") || member.FileInfo().IsDir() {
			continue
		}
		if len(reports) >= 64 || member.UncompressedSize64 > remaining {
			return nil, fmt.Errorf("Превышен лимит журналов GTSR")
		}
		remaining -= member.UncompressedSize64
		stream, err := member.Open()
		if err != nil {
			return nil, err
		}
		raw, err := io.ReadAll(io.LimitReader(stream, int64(member.UncompressedSize64)+1))
		stream.Close()
		if err != nil {
			return nil, err
		}
		if uint64(len(raw)) != member.UncompressedSize64 {
			return nil, fmt.Errorf("Неверный размер журнала %s", name)
		}
		log, err := inspectTransportFiltered(name, raw, filter)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		reports = append(reports, log)
	}
	if len(reports) == 0 && !hasActivity && !hasErrorReport {
		return nil, fmt.Errorf("В GTSR отсутствует журнал связи или событий")
	}
	return reports, nil
}

func inspectTransport(name string, data []byte) (reportMember, error) {
	return inspectTransportFiltered(name, data, nil)
}

func inspectTransportFiltered(name string, data []byte, filter responseFilter) (reportMember, error) {
	log := reportMember{Name: name, Status: map[string]int{}, Events: []M{}, ResponseAddresses: map[string]int{}, AddressDIDs: map[string]map[string]bool{}}
	rows := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf})))
	rows.FieldsPerRecord = -1
	rows.ReuseRecord = true
	header, err := rows.Read()
	if err != nil {
		return log, err
	}
	columns := map[string]int{}
	for index, label := range header {
		columns[strings.TrimSpace(label)] = index
	}
	for _, label := range []string{"Content", "Hour", "Min", "Sec", "mSec"} {
		if _, ok := columns[label]; !ok {
			return log, fmt.Errorf("В журнале отсутствует колонка %s", label)
		}
	}
	var pending M
	responseBytes, responseOffset := 0, 4
	appendEvent := func(event M) {
		if len(log.Events) < 500 {
			log.Events = append(log.Events, event)
		} else {
			log.Omitted++
		}
	}
	for {
		row, err := rows.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return log, err
		}
		log.Rows++
		field := func(label string) string {
			index, ok := columns[label]
			if !ok || index >= len(row) {
				return ""
			}
			return strings.TrimSpace(row[index])
		}
		s := field("Content")
		clock := fmt.Sprintf("%02s:%02s:%02s.%03s", field("Hour"), field("Min"), field("Sec"), field("mSec"))
		stamp := strings.Trim(strings.Join([]string{field("Year"), field("Month"), field("Day")}, "-"), "-")
		if stamp != "" {
			stamp += " "
		}
		stamp += clock
		if log.FirstClock == "" {
			log.FirstClock = stamp
		}
		log.LastClock = stamp
		event := M{"clock": clock, "row": log.Rows, "detail": s}
		if strings.HasPrefix(s, "Msg[") {
			responseBytes, responseOffset = 0, 4
			if match := iso15765Data.FindStringSubmatch(s); match != nil && match[1] == match[2] {
				flags, _ := strconv.ParseUint(match[3], 16, 32)
				if flags&0x0b == 0 {
					responseBytes, _ = strconv.Atoi(match[1])
					if flags&0x80 != 0 {
						responseOffset++
					}
				}
			}
		} else if strings.HasPrefix(s, `\__`) {
			words := strings.Fields(s)[1:]
			if len(words) == responseBytes && len(words) >= responseOffset+4 {
				raw, err := hex.DecodeString(strings.Join(words, ""))
				if err == nil && len(raw) == responseBytes && raw[responseOffset] == 0x62 {
					address := strings.ToUpper(strings.Join(words[:4], ""))
					if responseOffset == 5 {
						address += " / " + strings.ToUpper(words[4])
					}
					log.ResponseCount++
					did := strings.ToUpper(strings.Join(words[responseOffset+1:responseOffset+3], ""))
					log.ResponseAddresses[address]++
					if log.AddressDIDs[address] == nil {
						log.AddressDIDs[address] = map[string]bool{}
					}
					log.AddressDIDs[address][did] = true
					retain := len(log.Responses) < 200
					if filter != nil {
						retain = false
						if filter(address, stamp) {
							log.FilteredResponses++
							retain = len(log.Responses) < 3000
						}
					}
					if retain {
						log.Responses = append(log.Responses, M{"clock": stamp, "can": address, "did": did, "payload": strings.Join(words[responseOffset+3:], " "), "row": log.Rows})
					}
				}
			}
			responseBytes = 0
		}
		if didRequest.MatchString(s) {
			pending = event
		}
		if strings.Contains(s, "START_OF_MESSAGE") && pending != nil {
			pending["startOfMessageClock"] = clock
		}
		if match := transportStatus.FindStringSubmatch(s); match != nil {
			status := match[1]
			log.Status[status]++
			if status == "ERR_DEVICE_NOT_CONNECTED" || status == "ERR_NOT_UNIQUE" {
				if status == "ERR_DEVICE_NOT_CONNECTED" && pending != nil {
					event["precedingDID"] = pending
					pending = nil
				}
				event["status"] = status
				appendEvent(event)
			}
		}
	}
	return log, nil
}

func gtsrDirectory(root string) string { return filepath.Join(root, "data", "raw", "gtsr") }

func gtsrNames(root string) []string {
	entries, _ := os.ReadDir(gtsrDirectory(root))
	names := []string{}
	for _, entry := range entries {
		if entry.Type().IsRegular() && strings.EqualFold(filepath.Ext(entry.Name()), ".gtsr") {
			names = append(names, entry.Name())
		}
	}
	return names
}

func loadGTSR(root, name string) ([]reportMember, error) {
	return loadGTSRFiltered(root, name, nil)
}

func loadGTSRFiltered(root, name string, filter responseFilter) ([]reportMember, error) {
	for _, candidate := range gtsrNames(root) {
		if candidate != name {
			continue
		}
		f, err := os.Open(filepath.Join(gtsrDirectory(root), name))
		if err != nil {
			return nil, err
		}
		defer f.Close()
		data, err := io.ReadAll(io.LimitReader(f, maxGTSR+1))
		if err != nil {
			return nil, err
		}
		if len(data) > maxGTSR {
			return nil, fmt.Errorf("Отчёт GTSR превышает 32 МБ")
		}
		return inspectGTSRFiltered(data, filter)
	}
	return nil, fmt.Errorf("Отчёт GTSR не найден")
}

func saveGTSR(root string, data []byte) (string, error) {
	name := "import-" + digest(data) + ".gtsr"
	return saveImport(gtsrDirectory(root), name, data)
}

func saveImport(dir, name string, data []byte) (string, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	temp, err := os.CreateTemp(dir, ".import-*")
	if err != nil {
		return "", err
	}
	defer os.Remove(temp.Name())
	_, writeErr := temp.Write(data)
	closeErr := temp.Close()
	if writeErr != nil {
		return "", writeErr
	}
	if closeErr != nil {
		return "", closeErr
	}
	if err = os.Rename(temp.Name(), filepath.Join(dir, name)); err != nil {
		return "", err
	}
	return name, nil
}
