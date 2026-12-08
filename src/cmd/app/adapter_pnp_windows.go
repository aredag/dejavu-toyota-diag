package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

func adapterPresence() M {
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()
	shell := filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	cmd := exec.CommandContext(ctx, shell, "-NoProfile", "-NonInteractive", "-Command", `$ErrorActionPreference='Stop'; Get-PnpDevice -PresentOnly | Where-Object FriendlyName -eq 'MaxiFlash Bluetooth' | ForEach-Object Status`)
	configureChild(cmd)
	raw, err := cmd.Output()
	if err != nil {
		return M{"status": "unknown", "detail": "Проверка Windows PnP недоступна: " + err.Error()}
	}
	status := strings.TrimSpace(string(raw))
	if status == "" {
		return M{"status": "absent", "detail": "MaxiFlash Bluetooth отсутствует среди присутствующих устройств Windows"}
	}
	return M{"status": "found", "detail": "MaxiFlash Bluetooth · " + status}
}
