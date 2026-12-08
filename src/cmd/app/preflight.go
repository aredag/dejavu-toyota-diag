package main

import (
	"debug/pe"
	"os"
	"path/filepath"
	"time"
)

func recordingCheck(root string) M {
	dir := filepath.Join(root, "recordings")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return M{"path": dir, "ok": false, "detail": err.Error()}
	}
	file, err := os.CreateTemp(dir, ".preflight-*")
	if err != nil {
		return M{"path": dir, "ok": false, "detail": err.Error()}
	}
	_, writeErr := file.WriteString("preflight")
	closeErr := file.Close()
	removeErr := os.Remove(file.Name())
	for _, err := range []error{writeErr, closeErr, removeErr} {
		if err != nil {
			return M{"path": dir, "ok": false, "detail": err.Error()}
		}
	}
	return M{"path": dir, "ok": true, "detail": "Пробная запись и удаление прошли"}
}

func peCheck(path string, expected uint16) M {
	info := M{"path": path, "ok": false}
	f, err := pe.Open(path)
	if err != nil {
		info["detail"] = err.Error()
		return info
	}
	defer f.Close()
	info["ok"] = f.Machine == expected
	info["detail"] = "Архитектура x86 подтверждена"
	if f.Machine != expected {
		info["detail"] = "Ожидается x86"
	}
	return info
}

func preflight(root string, link *Link) M {
	guard := M{"ok": true, "detail": "Проверяемые процессы GTS+ не запущены"}
	if err := checkGTSClosed(); err != nil {
		guard = M{"ok": false, "detail": err.Error()}
	}
	view := link.view()
	return M{
		"checkedAt": time.Now().Format(time.RFC3339Nano), "gts": guard, "otherPrograms": otherDiagnosticProcesses(),
		"driver":    peCheck(str(view["driver"]), pe.IMAGE_FILE_MACHINE_I386),
		"worker":    embeddedWorkerCheck(),
		"recording": recordingCheck(root), "adapter": adapterPresence(),
		"connection": view["state"], "probe": latestProbe(view["events"].([]M)),
	}
}

func latestProbe(events []M) M {
	var result M
	active := false
	for _, e := range events {
		switch str(e["event"]) {
		case "connection":
			if e["message"] == "Worker started" {
				active = e["mode"] == "probe"
				if active {
					result = M{"time": e["time"], "status": "started"}
				}
			} else if active && e["message"] == "Worker exited" {
				if str(e["error"]) == "" && result["api"] != nil && result["status"] != "failed" {
					result["status"] = "complete"
				} else {
					result["status"] = "failed"
				}
				active = false
			}
		case "version":
			if active {
				for _, key := range []string{"api", "firmware", "dll"} {
					result[key] = e[key]
				}
			}
		case "voltage":
			if active && e["code"] == float64(0) {
				result["millivolts"] = e["millivolts"]
			}
		case "error":
			if active {
				result["status"] = "failed"
				result["error"] = e["message"]
			}
		}
	}
	return result
}
