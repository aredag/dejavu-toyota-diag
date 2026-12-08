//go:build windows

package main

import (
	"strings"
	"testing"
)

func TestGTSProcessConflictList(t *testing.T) {
	for _, name := range []string{"GTSPlus.exe", "gtsplusarbitration.exe", "GTSPlusOffliner.exe"} {
		got := findBlockedGTS([]byte("\"" + name + "\",\"123\",\"Console\"\r\n"))
		if !strings.EqualFold(strings.Trim(got, "\""), name) {
			t.Fatalf("missed %s", name)
		}
	}
	for _, name := range []string{"GTSPlusDataSync.exe", "Other.exe"} {
		if got := findBlockedGTS([]byte("\"" + name + "\",\"123\"\r\n")); got != "" {
			t.Fatalf("unexpected blocking: %s", got)
		}
	}
}
