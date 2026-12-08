package main

import (
	"debug/pe"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

func autelInstall() string {
	p := os.Getenv("ProgramFiles(x86)")
	if p == "" {
		p = `C:\Program Files (x86)`
	}
	return filepath.Join(p, "Autel", "PassThru", "Maxi PC Suit")
}
func toyotaCache() string {
	return `C:\Toyota Diagnostics\GTSPlus\Work\CacheData\LatestHealthCheckData.json`
}
func driverCandidates(root string) []string {
	w := os.Getenv("WINDIR")
	if w == "" {
		w = `C:\Windows`
	}
	return []string{filepath.Join(w, "SysWOW64", "MFBT432.DLL"), filepath.Join(autelInstall(), "MFBT432.dll"), filepath.Join(root, "drivers", "MFBT432.DLL")}
}
func healthCache(root string) M {
	vin := profileVIN(root)
	snapshot := healthPath(root, "builtin")
	warnings := []string{}
	var selected M
	var path string
	var stamp time.Time
	paths := append([]string{toyotaCache(), snapshot}, healthImports(root)...)
	for _, p := range paths {
		v, t, err := readHealth(p, vin)
		if err != nil {
			if p != toyotaCache() || !os.IsNotExist(err) {
				warnings = append(warnings, p+": "+err.Error())
			}
			continue
		}
		if selected == nil || t.After(stamp) {
			selected, path, stamp = v, p, t
		}
	}
	return M{"cache": selected, "path": path, "warnings": warnings, "historical": true}
}
func researchChecks(root string) []M {
	out := []M{}
	add := func(n, p, state, msg, action string) {
		out = append(out, M{"name": n, "path": p, "component": "Research", "state": state, "message": msg, "action": action})
	}
	for _, p := range driverCandidates(root) {
		f, e := pe.Open(p)
		if e != nil {
			add("Autel driver candidate", p, "WARN", e.Error(), "Другие найденные кандидаты могут работать; установку Autel не изменяем.")
			continue
		}
		m := f.Machine
		f.Close()
		if m != pe.IMAGE_FILE_MACHINE_I386 {
			add("Autel driver candidate", p, "WARN", fmt.Sprintf("PE 0x%04x", m), "Нужна x86 DLL.")
		} else {
			add("Autel driver candidate", p, "OK", "x86 PE; загрузка ещё не проверена", "")
		}
	}
	p := filepath.Join(autelInstall(), "VCIservice", "AdapterBtService.exe")
	if _, e := os.Stat(p); e != nil {
		add("Autel Bluetooth helper", p, "WARN", e.Error(), "Для Bluetooth может требоваться установленная служба Autel; локальная DLL не гарантирует соединение.")
	} else {
		add("Autel Bluetooth helper", p, "OK", "Файл найден; состояние службы не проверено", "")
	}
	h := healthCache(root)
	if h["cache"] == nil {
		add("Health Check cache", toyotaCache(), "WARN", "Нет подходящего кэша VIN", "Проверить путь GTS+ и VIN; импортировать исходный кэш.")
	} else {
		add("Health Check cache", str(h["path"]), "OK", "Исторический снимок с совпадающим VIN", "")
	}
	if runtime.GOOS == "windows" {
		c, e := net.DialTimeout("tcp", "127.0.0.1:50105", 300*time.Millisecond)
		if e != nil {
			add("GTS+ TCP 50105", "127.0.0.1:50105", "WARN", "Порт недоступен", "Для режима импорта это не препятствие. При необходимости запустить GTS+.")
		} else {
			c.Close()
			add("GTS+ TCP 50105", "127.0.0.1:50105", "OK", "TCP доступен; API не подтвержден", "")
		}
	}
	for _, name := range ddbNames {
		p := filepath.Join(root, "data", "research", "ddb", name)
		_, tables, e := readDDB(root, name)
		if e != nil {
			add("DDB "+name, p, "WARN", e.Error(), "Восстановить оригинальную DDB из своей копии GTS+ или архива v0.8.")
		} else {
			add("DDB "+name, p, "OK", fmt.Sprintf("Структура проверена: %d таблиц; значения не декодированы", len(tables)), "")
		}
	}

	return out
}
