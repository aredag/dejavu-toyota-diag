package main

import (
	"encoding/json"
	"fmt"
	"mytoyota/internal/ecumap"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

type M = map[string]any
type Msg struct {
	ProtocolID, RxStatus, TxFlags, Timestamp, DataSize, ExtraDataIndex uint32
	Data                                                               [4128]byte
}

func ptr(p unsafe.Pointer) uintptr { return uintptr(p) }
func emit(m M)                     { json.NewEncoder(os.Stdout).Encode(m) }
func msg(id uint32, data ...byte) Msg {
	m := Msg{ProtocolID: 6, DataSize: uint32(4 + len(data))}
	m.Data[0] = byte(id >> 24)
	m.Data[1] = byte(id >> 16)
	m.Data[2] = byte(id >> 8)
	m.Data[3] = byte(id)
	copy(m.Data[4:], data)
	return m
}
func cstr(b []byte) string {
	for i, v := range b {
		if v == 0 {
			return string(b[:i])
		}
	}
	return string(b)
}
func call(p *syscall.Proc, args ...uintptr) uint32 { r, _, _ := p.Call(args...); return uint32(r) }
func statusName(rc uint32) string {
	names := map[uint32]string{0: "STATUS_NOERROR", 1: "ERR_NOT_SUPPORTED", 2: "ERR_INVALID_CHANNEL_ID", 3: "ERR_INVALID_PROTOCOL_ID", 4: "ERR_NULL_PARAMETER", 5: "ERR_INVALID_IOCTL_VALUE", 6: "ERR_INVALID_FLAGS", 7: "ERR_FAILED", 8: "ERR_DEVICE_NOT_CONNECTED", 9: "ERR_TIMEOUT", 10: "ERR_INVALID_MSG", 11: "ERR_INVALID_TIME_INTERVAL", 12: "ERR_EXCEEDED_LIMIT", 13: "ERR_INVALID_MSG_ID", 14: "ERR_DEVICE_IN_USE", 15: "ERR_INVALID_IOCTL_ID", 16: "ERR_BUFFER_EMPTY", 17: "ERR_BUFFER_FULL", 18: "ERR_BUFFER_OVERFLOW", 19: "ERR_PIN_INVALID", 20: "ERR_CHANNEL_IN_USE", 21: "ERR_MSG_PROTOCOL_ID", 22: "ERR_INVALID_FILTER_ID", 23: "ERR_NO_FLOW_CONTROL", 24: "ERR_NOT_UNIQUE", 25: "ERR_INVALID_BAUDRATE", 26: "ERR_INVALID_DEVICE_ID"}
	if n, ok := names[rc]; ok {
		return n
	}
	return "UNKNOWN_J2534_ERROR"
}
func status(name string, rc uint32) error {
	emit(M{"event": "status", "operation": name, "code": rc, "message": name + ": " + statusName(rc)})
	if rc != 0 {
		return fmt.Errorf("%s: %s (%d)", name, statusName(rc), rc)
	}
	return nil
}
func main() {
	if e := run(); e != nil {
		emit(M{"event": "error", "message": e.Error()})
		os.Exit(1)
	}
}
func run() error {
	if runtime.GOARCH != "386" && runtime.GOARCH != "amd64" {
		return fmt.Errorf("x86 or x64 required")
	}
	if len(os.Args) != 3 {
		return fmt.Errorf("usage: probe|obd|toyota|ecu:ID DLL")
	}
	route, identity := ecumap.ForMode(os.Args[1])
	plan := ecumap.CandidatePlan(os.Args[1])
	if !identity && len(plan) == 0 && os.Args[1] != "probe" && os.Args[1] != "obd" && os.Args[1] != "obd-identify" && os.Args[1] != "obd-health" && os.Args[1] != "toyota" && os.Args[1] != "toyota-scan" {
		return fmt.Errorf("usage: probe|obd|toyota DLL")
	}
	if len(plan) > 0 {
		hasRead := false
		for _, candidate := range plan {
			hasRead = hasRead || candidate.Service != ""
		}
		if !hasRead {
			return checkECUCandidates(nil, 0, &atomic.Bool{}, plan)
		}
	}
	p := os.Args[2]
	if !filepath.IsAbs(p) {
		return fmt.Errorf("absolute DLL path required")
	}
	if _, e := os.Stat(p); e != nil {
		return e
	}
	release, e := claimVCI()
	if e != nil {
		return e
	}
	defer release()
	dll, e := syscall.LoadDLL(p)
	if e != nil {
		return fmt.Errorf("Не удалось загрузить %s: %w. Если DLL существует, проверь x86-разрядность и зависимые DLL; переустанови официальный драйвер Autel", p, e)
	}
	defer dll.Release()
	procs := map[string]*syscall.Proc{}
	for _, n := range []string{"PassThruOpen", "PassThruClose", "PassThruReadVersion", "PassThruIoctl", "PassThruConnect", "PassThruDisconnect", "PassThruStartMsgFilter", "PassThruWriteMsgs", "PassThruReadMsgs"} {
		pr, e := dll.FindProc(n)
		if e != nil {
			return fmt.Errorf("DLL не экспортирует %s: %w", n, e)
		}
		procs[n] = pr
	}
	if os.Args[1] == "toyota-scan" {
		pr, err := dll.FindProc("PassThruStopMsgFilter")
		if err != nil {
			return fmt.Errorf("DLL does not export required J2534 function PassThruStopMsgFilter: %w", err)
		}
		procs["PassThruStopMsgFilter"] = pr
	}
	var dev, ch uint32
	rc := call(procs["PassThruOpen"], 0, ptr(unsafe.Pointer(&dev)))
	if e = status("PassThruOpen", rc); e != nil {
		return e
	}
	defer call(procs["PassThruClose"], uintptr(dev))
	var fw, ver, api [256]byte
	rc = call(procs["PassThruReadVersion"], uintptr(dev), ptr(unsafe.Pointer(&fw[0])), ptr(unsafe.Pointer(&ver[0])), ptr(unsafe.Pointer(&api[0])))
	if e = status("PassThruReadVersion", rc); e != nil {
		return e
	}
	emit(M{"event": "version", "firmware": cstr(fw[:]), "dll": cstr(ver[:]), "api": cstr(api[:])})
	if !strings.Contains(cstr(api[:]), "04.04") {
		return fmt.Errorf("only J2534 04.04 supported")
	}
	var mv uint32
	rc = call(procs["PassThruIoctl"], uintptr(dev), 3, 0, ptr(unsafe.Pointer(&mv)))
	emit(M{"event": "voltage", "code": rc, "millivolts": mv})
	if rc == 8 {
		return fmt.Errorf("ERR_DEVICE_NOT_CONNECTED (8)")
	}
	if os.Args[1] == "probe" {
		return nil
	}
	if os.Args[1] == "toyota-scan" {
		var stop atomic.Bool
		go func() { var b [1]byte; os.Stdin.Read(b[:]); stop.Store(true) }()
		return scanToyotaECUs(procs, dev, &stop)
	}
	if len(plan) > 0 {
		var stop atomic.Bool
		go func() { var b [1]byte; os.Stdin.Read(b[:]); stop.Store(true) }()
		return checkECUCandidates(procs, dev, &stop, plan)
	}
	rc = call(procs["PassThruConnect"], uintptr(dev), 6, 0, 500000, ptr(unsafe.Pointer(&ch)))
	if e = status("PassThruConnect", rc); e != nil {
		return e
	}
	defer call(procs["PassThruDisconnect"], uintptr(ch))
	receive, transmit := uint32(0x7e8), uint32(0x7e0)
	if os.Args[1] == "toyota" {
		receive, transmit = engineResponseID, engineRequestID
	}
	mask, pattern, flow := msg(0xffffffff), msg(receive), msg(transmit)
	// The Autel driver expects frame padding on all three filter messages.
	mask.TxFlags, pattern.TxFlags, flow.TxFlags = 0x40, 0x40, 0x40
	var identityRequest Msg
	if identity {
		mask, pattern, flow, identityRequest = ecuIdentityMessages(route)
	}
	var fid uint32
	rc = call(procs["PassThruStartMsgFilter"], uintptr(ch), 3, ptr(unsafe.Pointer(&mask)), ptr(unsafe.Pointer(&pattern)), ptr(unsafe.Pointer(&flow)), ptr(unsafe.Pointer(&fid)))
	if e = status("PassThruStartMsgFilter", rc); e != nil {
		return e
	}
	var stop atomic.Bool
	go func() { var b [1]byte; os.Stdin.Read(b[:]); stop.Store(true) }()
	if identity {
		return queryECUIdentity(procs, ch, &stop, route, pattern, identityRequest)
	}
	if os.Args[1] == "obd-identify" {
		return readOBDIdentification(procs, ch, &stop)
	}
	if os.Args[1] == "obd-health" {
		return runOBDHealth(procs, ch, &stop)
	}
	if os.Args[1] == "toyota" {
		return readToyotaEngine(procs, ch, &stop)
	}
	query := func(pid byte) ([]byte, error) {
		// GTS+ uses the functional request ID for Mode 01; 0x7E0 is the flow-control ID.
		req := msg(0x7df, 1, pid)
		req.TxFlags = 0x40
		var n uint32 = 1
		r := call(procs["PassThruWriteMsgs"], uintptr(ch), ptr(unsafe.Pointer(&req)), ptr(unsafe.Pointer(&n)), 500)
		if r != 0 || n != 1 {
			return nil, fmt.Errorf("PassThruWriteMsgs: %s (%d), messages=%d", statusName(r), r, n)
		}
		started := time.Now()
		deadline := started.Add(900 * time.Millisecond)
		for time.Now().Before(deadline) && !stop.Load() {
			var res Msg
			n = 1
			r = call(procs["PassThruReadMsgs"], uintptr(ch), ptr(unsafe.Pointer(&res)), ptr(unsafe.Pointer(&n)), 100)
			if r == 9 || r == 16 {
				continue
			}
			if r != 0 {
				return nil, fmt.Errorf("PassThruReadMsgs: %s (%d)", statusName(r), r)
			}
			if n == 0 || res.RxStatus&0x0b != 0 || res.DataSize < 7 || res.DataSize > 4128 {
				continue
			}
			if res.Data[0] != 0 || res.Data[1] != 0 || res.Data[2] != 7 || res.Data[3] != 0xe8 || res.Data[4] != 0x41 || res.Data[5] != pid {
				continue
			}
			emit(M{"event": "timing", "pid": pid, "latencyMs": time.Since(started).Milliseconds()})
			return append([]byte{}, res.Data[6:res.DataSize]...), nil
		}
		if !stop.Load() {
			emit(M{"event": "timeout", "pid": pid, "requestCAN": "0x7DF", "responseCAN": "0x7E8", "latencyMs": time.Since(started).Milliseconds()})
		}
		return nil, nil
	}
	support, e := query(0)
	if e != nil {
		return e
	}
	if len(support) < 4 {
		return fmt.Errorf("no OBD mode 01 support bitmap from 7E8")
	}
	bitmap := uint32(support[0])<<24 | uint32(support[1])<<16 | uint32(support[2])<<8 | uint32(support[3])
	supported, enabled := []byte{}, []byte{}
	for pid := byte(1); pid <= 32; pid++ {
		if bitmap&(1<<(32-pid)) != 0 {
			supported = append(supported, pid)
		}
	}
	// Poll every advertised PID in this explicit, standard Mode 01 decode set.
	for _, pid := range []byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 31} {
		if bitmap&(1<<(32-pid)) != 0 {
			enabled = append(enabled, pid)
		}
	}
	asHex := func(pids []byte) []string {
		out := []string{}
		for _, pid := range pids {
			out = append(out, fmt.Sprintf("%02X", pid))
		}
		return out
	}
	// Follow only advertised support pages. A failed page leaves later coverage unknown.
	more := bitmap&1 != 0
	for base := 0x20; more && base <= 0xe0 && !stop.Load(); base += 0x20 {
		page, err := query(byte(base))
		if err != nil {
			return err
		}
		if len(page) != 4 {
			emit(M{"event": "support_page_unavailable", "pid": base})
			break
		}
		emit(M{"event": "support_page", "pid": base, "rawHex": fmt.Sprintf("%X", page)})
		bits := uint32(page[0])<<24 | uint32(page[1])<<16 | uint32(page[2])<<8 | uint32(page[3])
		for offset := 1; offset <= 32 && base+offset <= 255; offset++ {
			if bits&(uint32(1)<<(32-offset)) != 0 {
				supported = append(supported, byte(base+offset))
			}
		}
		more = bits&1 != 0
	}
	emit(M{"event": "ready", "advertisedPIDs": asHex(supported), "enabledPIDs": asHex(enabled)})
	// Preserve advertised values outside the decoded streaming set once as raw bytes.
	// Support bitmap PIDs are already recorded separately.
	streaming := map[byte]bool{}
	for _, pid := range enabled {
		streaming[pid] = true
	}
	for _, pid := range supported {
		if stop.Load() {
			break
		}
		if streaming[pid] || pid%0x20 == 0 {
			continue
		}
		raw, err := query(pid)
		if err != nil {
			return err
		}
		if len(raw) > 0 {
			emit(M{"event": "sample", "pid": pid, "name": fmt.Sprintf("Mode 01 PID %02X · raw", pid),
				"display": fmt.Sprintf("Raw % X", raw), "rawHex": fmt.Sprintf("%X", raw),
				"description": "Advertised standard PID, captured once without a decoded formula.", "unit": "",
				"source": "OBD-II Mode 01 · ECU 0x7E8"})
		}
		time.Sleep(250 * time.Millisecond)
	}
	miss := 0
	for !stop.Load() {
		any := false
		for _, pid := range enabled {
			if stop.Load() {
				break
			}
			raw, e := query(pid)
			if e != nil {
				return e
			}
			if len(raw) < 1 {
				continue
			}
			var val float64
			var name, unit, description, display string
			var displayParts []string
			switch pid {
			case 1:
				if len(raw) < 4 {
					continue
				}
				mil := "off"
				if raw[0]&0x80 != 0 {
					mil = "on"
				}
				name, description = "Monitor status since DTCs cleared", "MIL state and diagnostic trouble-code count reported by the engine ECU."
				display = fmt.Sprintf("MIL %s · %d DTCs · raw %02X %02X %02X %02X", mil, raw[0]&0x7f, raw[0], raw[1], raw[2], raw[3])
			case 2:
				if len(raw) < 2 {
					continue
				}
				name, description = "Freeze-frame trigger DTC", "The DTC associated with the stored freeze-frame snapshot; shown as raw bytes, not decoded into a fault description."
				display = fmt.Sprintf("%02X %02X", raw[0], raw[1])
			case 3:
				if len(raw) < 1 {
					continue
				}
				name, description = "Fuel system status", "Open/closed-loop fuel-control state reported for each available bank."
				displayParts = append(displayParts, "Bank 1: "+fuelSystemStatus(raw[0]))
				if len(raw) > 1 {
					displayParts = append(displayParts, "Bank 2: "+fuelSystemStatus(raw[1]))
				}
			case 4:
				val, name, unit = float64(raw[0])*100/255, "Calculated engine load", "%"
				description = "Calculated engine load; 0–100 percent scale."
			case 11:
				val, name, unit = float64(raw[0]), "Intake manifold pressure", "kPa"
				description = "Absolute pressure in the intake manifold."
			case 15:
				val, name, unit = float64(raw[0])-40, "Intake air temperature", "°C"
				description = "Intake-air temperature, with the standard 40 °C offset."
			case 16, 31:
				if len(raw) < 2 {
					continue
				}
				val = float64(uint16(raw[0])<<8 | uint16(raw[1]))
				if pid == 16 {
					val, name, unit = val/100, "Mass air flow", "g/s"
					description = "Air mass entering the engine per second."
				} else {
					name, unit = "Engine run time", "s"
					description = "Time since the engine was started."
				}
			case 5:
				val = float64(raw[0]) - 40
				name = "Coolant temperature"
				unit = "°C"
				description = "Engine coolant temperature, with the standard 40 °C offset."
			case 6, 7, 8, 9:
				val = (float64(raw[0])*100/128 - 100)
				banks := []string{"bank 1", "bank 1", "bank 2", "bank 2"}
				kinds := []string{"short-term", "long-term", "short-term", "long-term"}
				name, unit = kinds[pid-6]+" fuel trim · "+banks[pid-6], "%"
				description = "Fuel-mixture correction reported by the engine ECU; negative and positive values are relative to nominal fueling."
			case 10:
				val, name, unit = float64(raw[0])*3, "Fuel pressure", "kPa"
				description = "Gauge fuel pressure; standard scale is 3 kPa per data byte."
			case 14:
				val, name, unit = float64(raw[0])/2-64, "Ignition timing advance", "°"
				description = "Ignition timing advance relative to top dead center."
			case 12:
				if len(raw) < 2 {
					continue
				}
				val = float64(uint16(raw[0])<<8|uint16(raw[1])) / 4
				name = "Engine speed"
				unit = "rpm"
				description = "Engine crankshaft speed."
			case 13:
				val = float64(raw[0])
				name = "Vehicle speed"
				unit = "km/h"
				description = "Vehicle speed reported by the powertrain ECU."
			case 17:
				val = float64(raw[0]) * 100 / 255
				name = "Throttle position"
				unit = "%"
				description = "Absolute throttle position; 0–100 percent scale."
			}
			sample := M{"event": "sample", "pid": pid, "name": name, "unit": unit, "display": display, "displayParts": displayParts, "description": description,
				"source": "OBD-II Mode 01 · ECU 0x7E8"}
			if pid != 1 && pid != 2 && pid != 3 {
				sample["value"] = val
			}
			emit(sample)
			any = true
			time.Sleep(250 * time.Millisecond)
		}
		if !any {
			miss++
			if miss >= 3 {
				return fmt.Errorf("No supported OBD samples")
			}
		} else {
			miss = 0
		}
		time.Sleep(750 * time.Millisecond)
	}
	return nil
}

func fuelSystemStatus(value byte) string {
	statuses := map[byte]string{
		1: "open loop · insufficient temperature", 2: "closed loop · oxygen feedback",
		4: "open loop · engine load/deceleration", 8: "open loop · system fault",
		16: "closed loop · feedback fault",
	}
	if status, ok := statuses[value]; ok {
		return status
	}
	return fmt.Sprintf("unknown status 0x%02X", value)
}
