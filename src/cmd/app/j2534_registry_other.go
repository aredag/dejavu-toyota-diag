//go:build !windows

package main

func registeredDrivers() M {
	return M{"drivers": []M{}, "issues": []M{{"detail": "Реестр J2534 доступен в Windows"}}}
}
