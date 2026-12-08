//go:build !windows

package main

func adapterPresence() M {
	return M{"status": "unknown", "detail": "Проверка PnP доступна в Windows"}
}
