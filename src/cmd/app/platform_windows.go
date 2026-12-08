package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

func configureChild(c *exec.Cmd) { c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true} }
func openBrowser(u string) {
	// A dedicated profile keeps the fullscreen launch independent of the user's Edge windows.
	args := []string{"--start-fullscreen", "--app=" + u}
	if base := os.Getenv("LOCALAPPDATA"); base != "" {
		profile := filepath.Join(base, "MyToyotaDiagnostics", "Edge")
		if err := os.MkdirAll(profile, 0700); err == nil {
			args = append(args, "--user-data-dir="+profile, "--no-first-run")
		}
	}
	for _, p := range []string{filepath.Join(os.Getenv("ProgramFiles(x86)"), "Microsoft", "Edge", "Application", "msedge.exe"), filepath.Join(os.Getenv("ProgramFiles"), "Microsoft", "Edge", "Application", "msedge.exe")} {
		if _, e := os.Stat(p); e == nil {
			if exec.Command(p, args...).Start() == nil {
				return
			}
		}
	}
	c := exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", u)
	configureChild(c)
	c.Start()
}
