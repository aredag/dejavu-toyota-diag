package main

import (
	"debug/pe"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

func registeredDrivers() M {
	drivers := []M{}
	issues := []M{}
	const errorNoMoreItems = syscall.Errno(259)
	const keyPath = "SOFTWARE\\PassThruSupport.04.04"
	subkey, _ := syscall.UTF16PtrFromString(keyPath)
	for _, view := range []struct {
		name string
		flag uint32
	}{{"32-bit", syscall.KEY_WOW64_32KEY}, {"64-bit", syscall.KEY_WOW64_64KEY}} {
		var key syscall.Handle
		access := uint32(syscall.KEY_READ) | view.flag
		err := syscall.RegOpenKeyEx(syscall.HKEY_LOCAL_MACHINE, subkey, 0, access, &key)
		if err != nil {
			issues = append(issues, M{"view": view.name, "path": keyPath, "detail": err.Error()})
			continue
		}
		for i := uint32(0); ; i++ {
			var buf [256]uint16
			size := uint32(len(buf))
			err = syscall.RegEnumKeyEx(key, i, &buf[0], &size, nil, nil, nil, nil)
			if err != nil {
				if err != errorNoMoreItems {
					issues = append(issues, M{"view": view.name, "path": keyPath, "detail": err.Error()})
				}
				break
			}
			var child syscall.Handle
			if err = syscall.RegOpenKeyEx(key, &buf[0], 0, access, &child); err != nil {
				issues = append(issues, M{"view": view.name, "path": keyPath + "\\" + syscall.UTF16ToString(buf[:]), "detail": err.Error()})
				continue
			}
			path := strings.TrimSpace(registryText(child, "FunctionLibrary"))
			name := registryText(child, "Name")
			if name == "" {
				name = syscall.UTF16ToString(buf[:])
			}
			item := M{"view": view.name, "name": name, "vendor": registryText(child, "Vendor"), "path": path}
			syscall.RegCloseKey(child)
			if !filepath.IsAbs(path) {
				item["status"] = "Требуется абсолютный путь DLL"
			} else if binary, err := pe.Open(path); err != nil {
				item["status"] = err.Error()
			} else {
				switch binary.Machine {
				case pe.IMAGE_FILE_MACHINE_I386:
					item["architecture"] = "x86"
				case pe.IMAGE_FILE_MACHINE_AMD64:
					item["architecture"] = "x64"
				default:
					item["architecture"] = "Другая архитектура"
				}
				item["status"] = "PE открыт"
				binary.Close()
			}
			drivers = append(drivers, item)
		}
		syscall.RegCloseKey(key)
	}
	return M{"drivers": drivers, "issues": issues}
}

func registryText(key syscall.Handle, label string) string {
	name, _ := syscall.UTF16PtrFromString(label)
	var kind uint32
	buf := make([]uint16, 32768)
	size := uint32(len(buf) * 2)
	if syscall.RegQueryValueEx(key, name, nil, &kind, (*byte)(unsafe.Pointer(&buf[0])), &size) != nil {
		return ""
	}
	value := syscall.UTF16ToString(buf[:size/2])
	switch kind {
	case syscall.REG_SZ:
		return value
	case syscall.REG_EXPAND_SZ:
		pieces := strings.Split(value, "%")
		for i := 1; i+1 < len(pieces); i += 2 {
			if v, ok := os.LookupEnv(pieces[i]); ok {
				pieces[i] = v
			} else {
				pieces[i] = "%" + pieces[i] + "%"
			}
		}
		return strings.Join(pieces, "")
	default:
		return ""
	}
}
