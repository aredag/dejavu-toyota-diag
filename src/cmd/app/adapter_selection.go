package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type adapterSelection struct {
	Path           string `json:"path,omitempty"`
	Architecture   string `json:"architecture,omitempty"`
	Name           string `json:"name,omitempty"`
	ConnectionType string `json:"connectionType,omitempty"`
	Explicit       bool   `json:"explicit"`
}

func adapterSelectionPath(root string) string {
	return filepath.Join(root, "data", "settings", "j2534-driver.json")
}

func loadAdapterSelection(root string) adapterSelection {
	var selection adapterSelection
	b, err := os.ReadFile(adapterSelectionPath(root))
	if err == nil {
		_ = json.Unmarshal(b, &selection)
	}
	return selection
}

func registeredAdapter(path string) (M, bool) {
	return registeredAdapterFrom(path, arr(registeredDrivers()["drivers"]))
}

func registeredAdapterFrom(path string, registered []any) (M, bool) {
	clean := filepath.Clean(path)
	for _, item := range registered {
		driver := obj(item)
		candidate := str(driver["path"])
		if candidate != "" && strings.EqualFold(filepath.Clean(candidate), clean) {
			arch := str(driver["architecture"])
			if (arch == "x86" || arch == "x64") && str(driver["status"]) == "PE открыт" {
				return driver, true
			}
		}
	}
	return nil, false
}

func firstRegisteredDriver(registered []any) string {
	for _, item := range registered {
		driver := obj(item)
		path := str(driver["path"])
		architecture := str(driver["architecture"])
		if filepath.IsAbs(path) && str(driver["status"]) == "PE открыт" && (architecture == "x86" || architecture == "x64") {
			return path
		}
	}
	return ""
}

func saveAdapterSelection(root, path string) (adapterSelection, error) {
	if path == "" {
		selection := adapterSelection{ConnectionType: loadAdapterSelection(root).ConnectionType}
		if err := writeAdapterSelection(root, selection); err != nil {
			return selection, err
		}
		return selection, nil
	}
	if !filepath.IsAbs(path) {
		return adapterSelection{}, fmt.Errorf("путь драйвера должен быть абсолютным")
	}
	item, ok := registeredAdapter(path)
	if !ok {
		return adapterSelection{}, fmt.Errorf("драйвер не найден в J2534 registry или его PE/архитектура не подтверждены; произвольные DLL не загружаются")
	}
	selection := adapterSelection{Path: str(item["path"]), Architecture: str(item["architecture"]), Name: str(item["name"]), ConnectionType: loadAdapterSelection(root).ConnectionType, Explicit: true}
	if err := writeAdapterSelection(root, selection); err != nil {
		return adapterSelection{}, err
	}
	return selection, nil
}

func saveAdapterConnectionType(root, connectionType string) (adapterSelection, error) {
	switch connectionType {
	case "unknown", "usb", "bluetooth":
	default:
		return adapterSelection{}, fmt.Errorf("connection type must be unknown, usb, or bluetooth")
	}
	selection := loadAdapterSelection(root)
	selection.ConnectionType = connectionType
	if err := writeAdapterSelection(root, selection); err != nil {
		return adapterSelection{}, err
	}
	return resolvedAdapter(root), nil
}

func writeAdapterSelection(root string, selection adapterSelection) error {
	path := adapterSelectionPath(root)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(selection, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0600); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

func resolvedAdapter(root string) adapterSelection {
	selected := loadAdapterSelection(root)
	if selected.Explicit {
		if item, ok := registeredAdapter(selected.Path); ok {
			return adapterSelection{Path: str(item["path"]), Architecture: str(item["architecture"]), Name: str(item["name"]), ConnectionType: selected.ConnectionType, Explicit: true}
		}
	}
	path := defaultDriver(root)
	item, ok := registeredAdapter(path)
	if ok {
		return adapterSelection{Path: path, Architecture: str(item["architecture"]), Name: str(item["name"]), ConnectionType: selected.ConnectionType}
	}
	return adapterSelection{Path: path, Architecture: "unknown", Name: "Автоматический выбор", ConnectionType: selected.ConnectionType}
}
