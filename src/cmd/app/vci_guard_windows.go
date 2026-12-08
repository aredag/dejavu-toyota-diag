package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

func checkGTSClosed() error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, filepath.Join(os.Getenv("SystemRoot"), "System32", "tasklist.exe"), "/FO", "CSV", "/NH")
	configureChild(cmd)
	data, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("Не удалось проверить процессы GTS+: %w", err)
	}
	if image := findBlockedGTS(data); image != "" {
		return fmt.Errorf("Перед прямым подключением закройте %s", image)
	}
	return nil
}

func findBlockedGTS(data []byte) string {
	for _, row := range strings.Split(string(data), "\n") {
		image, _, _ := strings.Cut(row, ",")
		switch strings.ToLower(strings.Trim(image, "\"")) {
		case "gtsplus.exe", "gtsplusarbitration.exe", "gtsplusoffliner.exe":
			return image
		}
	}
	return ""
}

// Advisory only: these exact images are not an exhaustive conflict check.
func otherDiagnosticProcesses() M {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, filepath.Join(os.Getenv("SystemRoot"), "System32", "tasklist.exe"), "/FO", "CSV", "/NH")
	configureChild(cmd)
	data, err := cmd.Output()
	if err != nil {
		return M{"checked": false, "detail": "Проверка процессов недоступна: " + err.Error(), "found": []string{}}
	}
	found := []string{}
	seen := map[string]bool{}
	for _, row := range strings.Split(string(data), "\n") {
		image, _, _ := strings.Cut(row, ",")
		name := strings.Trim(strings.TrimSpace(image), "\"")
		key := strings.ToLower(name)
		switch key {
		case "techstream.exe", "pcsuite.exe", "pclink.exe", "gtsplusdatasync.exe":
			if !seen[key] {
				found = append(found, name)
				seen[key] = true
			}
		}
	}
	return M{"checked": true, "found": found, "detail": "Только Techstream.exe, PCSuite.exe, PCLink.exe и GTSPlusDataSync.exe; наличие процесса не доказывает занятие VCI, а отсутствие не исключает другие конфликты."}
}
