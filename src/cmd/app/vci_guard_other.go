//go:build !windows

package main

func checkGTSClosed() error { return nil }

func otherDiagnosticProcesses() M {
	return M{"checked": false, "detail": "Проверка процессов доступна только в Windows", "found": []string{}}
}
