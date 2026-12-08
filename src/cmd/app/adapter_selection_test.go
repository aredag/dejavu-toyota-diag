package main

import (
	"path/filepath"
	"testing"
)

func TestRegisteredAdapterRequiresRegistryEntryAndKnownPEArchitecture(t *testing.T) {
	path := filepath.Clean(`C:\Drivers\pass.dll`)
	registered := []any{
		M{"path": path, "architecture": "x86", "status": "PE открыт", "name": "PassThru"},
		M{"path": `C:\Drivers\broken.dll`, "architecture": "unknown", "status": "PE ошибка"},
	}
	if item, ok := registeredAdapterFrom(path, registered); !ok || str(item["architecture"]) != "x86" {
		t.Fatalf("valid registered x86 not accepted: %#v, %v", item, ok)
	}
	if _, ok := registeredAdapterFrom(`C:\Drivers\unregistered.dll`, registered); ok {
		t.Fatal("unregistered DLL must not be loadable")
	}
	if _, ok := registeredAdapterFrom(`C:\Drivers\broken.dll`, registered); ok {
		t.Fatal("DLL without verified PE architecture must not be loadable")
	}
}

func TestAutomaticFallbackSelectsOnlyRegisteredReadableArchitecture(t *testing.T) {
	registered := []any{
		M{"path": `C:\Drivers\missing.dll`, "architecture": "x86", "status": "PE ошибка"},
		M{"path": `C:\Drivers\arm.dll`, "architecture": "arm64", "status": "PE открыт"},
		M{"path": `C:\Drivers\valid64.dll`, "architecture": "x64", "status": "PE открыт"},
	}
	if got := firstRegisteredDriver(registered); got != `C:\Drivers\valid64.dll` {
		t.Fatalf("fallback selected %q", got)
	}
	if got := firstRegisteredDriver([]any{M{"path": `relative.dll`, "architecture": "x86", "status": "PE открыт"}}); got != "" {
		t.Fatalf("relative driver path accepted: %q", got)
	}
}

func TestEmbeddedWorkerArchitecturesAreDistinctAndValidated(t *testing.T) {
	x86, err := extractWorkerArchitecture("x86")
	if err != nil {
		t.Fatal(err)
	}
	defer removeExtractedWorker(x86)
	x64, err := extractWorkerArchitecture("x64")
	if err != nil {
		t.Fatal(err)
	}
	defer removeExtractedWorker(x64)
	if x86 == x64 {
		t.Fatal("architectures must extract to distinct worker files")
	}
	if _, err := extractWorkerArchitecture("arm64"); err == nil {
		t.Fatal("unsupported architecture must be rejected")
	}
}
