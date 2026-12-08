package main

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

var ddbNames = []string{"Engine_P5.ddb", "Engine_CM_P6.ddb", "HV_P5.ddb", "HV_Battery_P5.ddb", "MG_P5.ddb", "ABS_P5.ddb"}

type ddbTable struct {
	ID         uint16 `json:"id"`
	Count      uint32 `json:"count"`
	Bytes      uint32 `json:"bytes"`
	Offset     int    `json:"offset"`
	RecordSize uint32 `json:"recordSize"`
}

func parseDDB(b []byte) ([]ddbTable, error) {
	if len(b) < 44 || !bytes.Equal(b[10:27], []byte("DiagTool DataCtrl")) {
		return nil, fmt.Errorf("неверная сигнатура DDB")
	}
	p := int(binary.LittleEndian.Uint32(b[40:44]))
	if p < 44 || p >= len(b) {
		return nil, fmt.Errorf("некорректное смещение первой таблицы")
	}
	out := []ddbTable{}
	seen := map[uint16]bool{}
	for p < len(b) {
		if len(b)-p < 10 {
			return nil, fmt.Errorf("неполный заголовок таблицы: 0x%X", p)
		}
		id := binary.LittleEndian.Uint16(b[p : p+2])
		count := binary.LittleEndian.Uint32(b[p+2 : p+6])
		size := binary.LittleEndian.Uint32(b[p+6 : p+10])
		if id == 0 || seen[id] || count == 0 || size == 0 || uint64(size) > uint64(len(b)-p-10) || size%count != 0 {
			return nil, fmt.Errorf("некорректная или неподдерживаемая таблица %d: 0x%X", id, p)
		}
		seen[id] = true
		out = append(out, ddbTable{id, count, size, p, size / count})
		p += 10 + int(size)
	}
	return out, nil
}
func readDDB(root, name string) ([]byte, []ddbTable, error) {
	allowed := false
	for _, v := range ddbNames {
		if name == v {
			allowed = true
			break
		}
	}
	if !allowed {
		return nil, nil, fmt.Errorf("неизвестная база")
	}
	path := filepath.Join(root, "data", "research", "ddb", name)
	f, e := os.Stat(path)
	if e != nil {
		return nil, nil, e
	}
	if f.Size() > 32<<20 {
		return nil, nil, fmt.Errorf("файл слишком большой")
	}
	b, e := os.ReadFile(path)
	if e != nil {
		return nil, nil, e
	}
	t, e := parseDDB(b)
	return b, t, e
}
func ddbOverview(root string) M {
	dbs := []M{}
	nt, nr := 0, 0
	for _, name := range ddbNames {
		b, t, e := readDDB(root, name)
		if e != nil {
			dbs = append(dbs, M{"name": name, "error": e.Error()})
			continue
		}
		n := 0
		for _, v := range t {
			n += int(v.Count)
		}
		nt += len(t)
		nr += n
		dbs = append(dbs, M{"name": name, "tables": t, "bytes": len(b), "records": n, "sha256": digest(b)})
	}
	return M{"databases": dbs, "tableCount": nt, "recordCount": nr, "structuralOnly": true}
}
func ddbPreview(root, name, tableID, pageString string) (M, error) {
	b, t, e := readDDB(root, name)
	if e != nil {
		return nil, e
	}
	id, e := strconv.Atoi(tableID)
	if e != nil || id < 1 || id > 65535 {
		return nil, fmt.Errorf("неверный ID таблицы")
	}
	page := 0
	if pageString != "" {
		page, e = strconv.Atoi(pageString)
		if e != nil || page < 0 || page > 100000 {
			return nil, fmt.Errorf("неверная страница")
		}
	}
	for _, v := range t {
		if int(v.ID) != id {
			continue
		}
		start := page * 25
		if start >= int(v.Count) {
			return nil, fmt.Errorf("страница вне диапазона")
		}
		if v.RecordSize > 4096 {
			return nil, fmt.Errorf("размер записи превышает лимит предпросмотра")
		}
		end := start + 25
		if end > int(v.Count) {
			end = int(v.Count)
		}
		rows := []M{}
		for i := start; i < end; i++ {
			p := v.Offset + 10 + i*int(v.RecordSize)
			rows = append(rows, M{"index": i, "offset": p, "hex": hex.EncodeToString(b[p : p+int(v.RecordSize)])})
		}
		return M{"table": v, "page": page, "pages": (int(v.Count) + 24) / 25, "rows": rows}, nil
	}
	return nil, fmt.Errorf("таблица не найдена")
}
