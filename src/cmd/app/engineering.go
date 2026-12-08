package main

import (
	"archive/zip"
	"bufio"
	"bytes"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"mytoyota/internal/ecumap"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

func engineeringDDBTable(root, name, idText string) (M, error) {
	data, tables, err := readDDB(root, name)
	if err != nil {
		return nil, err
	}
	id, err := strconv.Atoi(idText)
	if err != nil || id < 0 || id > 65535 {
		return nil, fmt.Errorf("Неверный ID таблицы")
	}
	if id == 0 {
		if len(data) > 8<<20 {
			return nil, fmt.Errorf("Файл превышает лимит 8 МиБ")
		}
		return M{"name": name, "table": M{"id": 0, "offset": -10, "recordSize": 0, "bytes": len(data)}, "data": data, "wholeFile": true, "structuralOnly": true}, nil
	}
	for _, t := range tables {
		if int(t.ID) == id {
			if t.Bytes > 8<<20 {
				return nil, fmt.Errorf("Таблица превышает лимит 8 МиБ")
			}
			start := t.Offset + 10
			return M{"name": name, "table": t, "data": data[start : start+int(t.Bytes)], "structuralOnly": true}, nil
		}
	}
	return nil, fmt.Errorf("Таблица не найдена")
}

var engineeringFlags = regexp.MustCompile(`(?:TxF|RxS)=0x([0-9A-Fa-f]+)`)
var engineeringTxLength = regexp.MustCompile(`(?:^|\s)(\d+) bytes`)

// engineeringRows is a read-only view of original lines, not a request/response correlator.
func engineeringRows(root, kind, name, filter, timeText, ecu, direction, typ, status, layer string, offset int) (M, error) {
	if offset < 0 || offset > 1000000 {
		return nil, fmt.Errorf("Некорректное смещение")
	}
	const limit = 250
	result := []M{}
	total := 0
	visited := 0
	accept := func(row M) {
		visited++
		text := strings.ToLower(fmt.Sprint(row["detail"]))
		if filter != "" && !strings.Contains(text, strings.ToLower(filter)) {
			return
		}
		if timeText != "" && !strings.Contains(strings.ToLower(str(row["clock"])), strings.ToLower(timeText)) {
			return
		}
		if ecu != "" && !engineeringMatchesECU(row, ecu) {
			return
		}
		if direction != "" && str(row["direction"]) != direction {
			return
		}
		if typ != "" && str(row["type"]) != typ {
			return
		}
		if status != "" && str(row["status"]) != status {
			return
		}
		if layer != "" && str(row["layer"]) != layer {
			return
		}
		if total >= offset && len(result) < limit {
			result = append(result, row)
		}
		total++
	}
	switch kind {
	case "j2534":
		raw, err := readRecording(root, name)
		if err != nil {
			return nil, err
		}
		scan := bufio.NewScanner(bytes.NewReader(raw))
		scan.Buffer(make([]byte, 4096), 1<<20)
		line := 0
		for scan.Scan() {
			line++
			var event M
			err := json.Unmarshal(scan.Bytes(), &event)
			if err != nil {
				accept(M{"member": name, "row": line, "clock": "", "direction": "unknown", "type": "invalid", "status": "unknown", "layer": "unknown", "detail": string(scan.Bytes())})
				continue
			}
			eventType := str(event["event"])
			state := "other"
			if eventType == "error" || eventType == "timeout" {
				state = "error"
			} else if eventType == "sample" {
				state = "ok"
			}
			accept(M{"member": name, "row": line, "clock": event["time"], "direction": "unknown", "type": eventType, "status": state, "layer": "unknown", "sourceKind": "j2534", "ecuId": event["ecuId"], "detail": string(scan.Bytes())})
		}
		if err := scan.Err(); err != nil {
			return nil, err
		}
	case "gtsr":
		found := false
		for _, n := range gtsrNames(root) {
			if n == name {
				found = true
				break
			}
		}
		if !found {
			return nil, fmt.Errorf("Отчёт не найден")
		}
		f, err := os.Open(filepath.Join(gtsrDirectory(root), name))
		if err != nil {
			return nil, err
		}
		defer f.Close()
		info, err := f.Stat()
		if err != nil || info.Size() > maxGTSR {
			return nil, fmt.Errorf("Некорректный размер GTSR")
		}
		z, err := zip.NewReader(f, info.Size())
		if err != nil {
			return nil, err
		}
		var totalExpanded uint64
		members := 0
		for _, member := range z.File {
			base := filepath.Base(member.Name)
			if !strings.HasPrefix(base, "com_") || !strings.HasSuffix(base, ".log") || member.FileInfo().IsDir() {
				continue
			}
			members++
			totalExpanded += member.UncompressedSize64
			if members > 64 || totalExpanded > maxGTSRExpanded {
				return nil, fmt.Errorf("Превышен лимит журналов")
			}
			stream, err := member.Open()
			if err != nil {
				return nil, err
			}
			r := csv.NewReader(io.LimitReader(stream, int64(member.UncompressedSize64)+1))
			r.FieldsPerRecord = -1
			headers, err := r.Read()
			if err != nil {
				stream.Close()
				return nil, err
			}
			columns := map[string]int{}
			for i, h := range headers {
				columns[strings.TrimSpace(strings.TrimPrefix(h, "\ufeff"))] = i
			}
			if _, ok := columns["Content"]; !ok {
				stream.Close()
				return nil, fmt.Errorf("Нет колонки Content")
			}
			line := 0
			nextDirection := "unknown"
			nextFlags := uint64(0)
			nextFlagsKnown := false
			nextExpected := -1
			for {
				record, err := r.Read()
				if err == io.EOF {
					break
				}
				if err != nil {
					stream.Close()
					return nil, err
				}
				line++
				field := func(k string) string {
					i, ok := columns[k]
					if !ok || i >= len(record) {
						return ""
					}
					return strings.TrimSpace(record[i])
				}
				detail := field("Content")
				clock := strings.Join([]string{field("Year"), field("Month"), field("Day")}, "-") + " " + strings.Join([]string{field("Hour"), field("Min"), field("Sec")}, ":") + "." + field("mSec")
				timeFields := []string{"Year", "Month", "Day", "Hour", "Min", "Sec", "mSec"}
				numbers := make([]int, len(timeFields))
				validClock := true
				for i, k := range timeFields {
					n, e := strconv.Atoi(field(k))
					if e != nil {
						validClock = false
						break
					}
					numbers[i] = n
				}
				if validClock {
					clock = fmt.Sprintf("%04d-%02d-%02d %02d:%02d:%02d.%03d", numbers[0], numbers[1], numbers[2], numbers[3], numbers[4], numbers[5], numbers[6])
				}
				d := "unknown"
				t := "event"
				state := "other"
				hexText := ""
				frameReliable := false
				layer := "unknown"
				if strings.HasPrefix(detail, "Msg[") {
					nextDirection = "unknown"
					nextFlagsKnown = false
					nextExpected = -1
					if strings.Contains(detail, "ISO15765") {
						if match := engineeringFlags.FindStringSubmatch(detail); match != nil {
							nextFlags, _ = strconv.ParseUint(match[1], 16, 32)
							nextFlagsKnown = true
						}
					}
					if strings.Contains(detail, "TxF=") {
						nextDirection = "tx"
						if match := engineeringTxLength.FindStringSubmatch(detail); match != nil {
							nextExpected, _ = strconv.Atoi(match[1])
						}
					}
					if strings.Contains(detail, "RxS=") {
						nextDirection = "rx"
						if match := iso15765Data.FindStringSubmatch(detail); match != nil && match[1] == match[2] {
							nextExpected, _ = strconv.Atoi(match[1])
						}
					}
				}
				if strings.HasPrefix(detail, `\__`) {
					words := strings.Fields(detail)
					if len(words) > 1 {
						candidate := strings.Join(words[1:], "")
						if _, err := hex.DecodeString(candidate); err == nil {
							hexText = strings.ToUpper(strings.Join(words[1:], " "))
							raw, _ := hex.DecodeString(candidate)
							frameReliable = nextFlagsKnown && nextExpected >= 0 && len(raw) == nextExpected && (nextDirection != "rx" || nextFlags&0x0b == 0)
							if frameReliable && nextDirection == "rx" && nextFlagsKnown && nextFlags&0x8b == 0 && len(raw) >= 7 && raw[4] == 0x7f {
								layer = "ecu_possible"
								state = "error"
							}
							d = nextDirection
							t = "frame"
						}
					}
					nextDirection = "unknown"
				}
				if match := transportStatus.FindStringSubmatch(detail); match != nil {
					t = "status"
					state = "ok"
					if strings.HasPrefix(match[1], "ERR_") {
						state = "error"
						layer = "transport"
						if match[1] == "ERR_DEVICE_NOT_CONNECTED" {
							layer = "vci"
						}
					}
				}
				accept(M{"member": base, "row": line, "clock": clock, "direction": d, "type": t, "status": state, "hex": hexText, "addressingKnown": frameReliable, "extendedAddressing": nextFlags&0x80 != 0, "layer": layer, "detail": detail})
			}
			stream.Close()
		}
	default:
		return nil, fmt.Errorf("Неизвестный источник")
	}
	return M{"source": name, "kind": kind, "rows": result, "offset": offset, "limit": limit, "total": total, "visited": visited}, nil
}

// Attribution is restricted to a confirmed 11-bit response/request address and extension.
func engineeringMatchesECU(row M, ecu string) bool {
	if row["sourceKind"] == "j2534" {
		return str(row["ecuId"]) == ecu && ecu != ""
	}
	if row["addressingKnown"] != true {
		return false
	}
	route, ok := ecumap.ForMode("ecu:" + ecu)
	if !ok {
		return false
	}
	raw, err := hex.DecodeString(strings.ReplaceAll(str(row["hex"]), " ", ""))
	if err != nil || len(raw) < 4 {
		return false
	}
	address := strings.ToUpper(fmt.Sprintf("%X", uint32(raw[0])<<24|uint32(raw[1])<<16|uint32(raw[2])<<8|uint32(raw[3])))
	match := func(want string, ext *byte) bool {
		if address != strings.TrimLeft(strings.ToUpper(want), "0") {
			return false
		}
		if ext == nil {
			return row["extendedAddressing"] == false
		}
		return row["extendedAddressing"] == true && len(raw) >= 5 && raw[4] == *ext
	}
	switch str(row["direction"]) {
	case "tx":
		return match(route.RequestCAN, route.TxExt)
	case "rx":
		return match(route.ResponseCAN, route.RxExt)
	}
	return false
}
