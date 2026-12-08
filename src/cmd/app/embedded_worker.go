package main

import (
	"bytes"
	"debug/pe"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const embeddedWorkerName = "j2534_worker_x86.bin"
const embeddedWorkerX64Name = "j2534_worker_x64.bin"

func embeddedWorkerCheck() M {
	result := M{"path": "Встроен в приложение", "ok": false}
	data, err := assets.ReadFile(embeddedWorkerName)
	if err != nil {
		result["detail"] = err.Error()
		return result
	}
	file, err := pe.NewFile(bytes.NewReader(data))
	if err != nil {
		result["detail"] = err.Error()
		return result
	}
	defer file.Close()
	result["ok"] = file.Machine == pe.IMAGE_FILE_MACHINE_I386
	result["detail"] = "Встроенный worker x86 готов к извлечению при подключении"
	if result["ok"] != true {
		result["detail"] = "Неверная архитектура встроенного worker"
	}
	return result
}
func extractWorker() (string, error) {
	return extractWorkerArchitecture("x86")
}

func extractWorkerArchitecture(architecture string) (string, error) {
	name := embeddedWorkerName
	want := uint16(pe.IMAGE_FILE_MACHINE_I386)
	if architecture == "x64" {
		name = embeddedWorkerX64Name
		want = pe.IMAGE_FILE_MACHINE_AMD64
	} else if architecture != "x86" {
		return "", fmt.Errorf("неподдерживаемая архитектура worker: %s", architecture)
	}
	data, err := assets.ReadFile(name)
	if err != nil {
		return "", err
	}
	file, err := pe.NewFile(bytes.NewReader(data))
	if err != nil {
		return "", fmt.Errorf("встроенный worker повреждён: %w", err)
	}
	actual := file.Machine
	file.Close()
	if actual != want {
		return "", fmt.Errorf("встроенный worker имеет архитектуру 0x%04X, ожидалась %s", actual, architecture)
	}
	output, err := os.CreateTemp("", "mytoyota-worker-*.exe")
	if err != nil {
		return "", err
	}
	path := output.Name()
	if _, err = output.Write(data); err != nil {
		output.Close()
		os.Remove(path)
		return "", err
	}
	if err = output.Close(); err != nil {
		os.Remove(path)
		return "", err
	}
	return path, nil
}
func removeExtractedWorker(path string) {
	if filepath.Dir(path) == os.TempDir() && strings.HasPrefix(filepath.Base(path), "mytoyota-worker-") {
		_ = os.Remove(path)
	}
}
