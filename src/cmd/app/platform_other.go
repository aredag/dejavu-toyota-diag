//go:build !windows

package main

import "os/exec"

func configureChild(c *exec.Cmd) {}
func openBrowser(u string)       { exec.Command("xdg-open", u).Start() }
