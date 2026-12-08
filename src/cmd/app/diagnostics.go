package main

import (
	"debug/pe"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"
)

type DiagnosticLog struct {
	mu        sync.Mutex
	disk      rotatingLog
	entries   []M
	diskError string
}

func newDiagnosticLog(root string) *DiagnosticLog {
	d := &DiagnosticLog{disk: rotatingLog{
		dir:      filepath.Join(root, "logs", "global"),
		prefix:   fmt.Sprintf("%s-%d", time.Now().Format("20060102-150405.000"), os.Getpid()),
		maxFiles: globalLogFiles, maxBytes: globalLogLimit,
	}, entries: []M{}}

	return d
}
func (d *DiagnosticLog) add(level, code, component, message, action string, detail any) {
	if d == nil {
		return
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	m := M{"time": time.Now().Format(time.RFC3339Nano), "level": level, "code": code, "component": component, "message": message, "action": action, "detail": detail}
	d.entries = append(d.entries, m)
	if len(d.entries) > 2000 {
		d.entries = d.entries[len(d.entries)-2000:]
	}
	line, err := json.Marshal(m)
	if err == nil {
		err = d.disk.append(append(line, '\n'))
	}
	if err != nil {
		d.diskError = err.Error()
	} else {
		d.diskError = ""
	}

}
func (d *DiagnosticLog) view() M {
	d.mu.Lock()
	defer d.mu.Unlock()
	return M{"path": d.disk.path, "maxFiles": globalLogFiles, "maxFileBytes": globalLogLimit, "directory": d.disk.dir, "diskError": d.diskError, "entries": append([]M{}, d.entries...)}
}
func (d *DiagnosticLog) exportGlobal() ([]byte, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.disk.export()
}
func checks(root string) []M {
	out := []M{}
	add := func(name, path, component, level, action string) {
		_, e := os.Stat(path)
		state := "OK"
		message := "Найдено"
		if e != nil {
			state = level
			message = e.Error()
		}
		out = append(out, M{"name": name, "path": path, "component": component, "state": state, "message": message, "action": action})
	}
	worker := embeddedWorkerCheck()
	workerState := "OK"
	if worker["ok"] != true {
		workerState = "ERROR"
	}
	out = append(out, M{"name": "Встроенный J2534 worker x86", "path": worker["path"], "component": "J2534", "state": workerState, "message": worker["detail"], "action": "Восстановить приложение из проверенной копии."})
	add("Autel MaxiFlash Bluetooth DLL", driver(root), "J2534", "ERROR", "Установить оригинальный Autel Maxi PC Suite и его J2534-драйвер. Если установлен, проверить путь и разрядность x86.")
	if _, err := os.Stat(driver(root)); err == nil {
		state := "OK"
		message := "32-bit x86"
		f, e := pe.Open(driver(root))
		if e != nil {
			state = "ERROR"
			message = e.Error()
		} else {
			if f.Machine != pe.IMAGE_FILE_MACHINE_I386 {
				state = "ERROR"
				message = fmt.Sprintf("Неверная архитектура PE: 0x%04X", f.Machine)
			}
			f.Close()
		}
		out = append(out, M{"name": "Разрядность Autel DLL", "path": driver(root), "component": "J2534", "state": state, "message": message, "action": "Нужен оригинальный драйвер Autel J2534 x86; не подменяй DLL неподходящей версией."})
	}

	add("GTSE sample folder", filepath.Join(root, "data", "raw", "gtse"), "Offline", "WARN", "Восстановить папку data/raw/gtse или импортировать GTSE вручную.")
	add("GTS+ UserData", gtsDir(), "GTS+", "WARN", "Установить/открыть GTS+ или импортировать сохранённый GTSE вручную. Для J2534 GTS+ не нужен.")
	for _, n := range []string{"vehicle-profile.json", "ecu-catalog.json", "health-check-2026-12-05.json", "gtsr-summary.json", "gtsr-activity.json", "inventory.json", "observed-did.csv", "signal-catalog.csv"} {
		add(n, filepath.Join(root, "data", "catalog", n), "Offline", "WARN", "Восстановить data/catalog из архива приложения.")
	}
	state := "OK"
	msg := runtime.GOOS + " / " + runtime.GOARCH
	if runtime.GOOS != "windows" {
		state = "WARN"
		msg += "; live доступен только на Windows"
	}
	out = append(out, M{"name": "Операционная система", "state": state, "component": "Runtime", "message": msg, "action": "Для прямой диагностики запустить приложение на Windows x64."})
	return append(out, researchChecks(root)...)
}
func logChecks(d *DiagnosticLog, root string) {
	for _, c := range checks(root) {
		level := str(c["state"])
		if level == "OK" {
			level = "INFO"
		}
		d.add(level, "CHECK_FILE", str(c["component"]), fmt.Sprintf("%s: %s", c["name"], c["message"]), str(c["action"]), c["path"])
	}
}
