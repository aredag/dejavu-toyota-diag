//go:build windows

package main

import (
	"encoding/hex"
	"fmt"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"mytoyota/internal/obdhealth"
)

type obdHealthReply struct {
	state   string
	payload []byte
	nrc     string
	latency int64
}

// runOBDHealth performs a bounded, one-shot read-only emissions health check.
// It deliberately uses only standard services and a single functional OBD address.
func runOBDHealth(procs map[string]*syscall.Proc, ch uint32, stop *atomic.Bool) error {
	query := func(service byte, params ...byte) (obdHealthReply, error) {
		if stop.Load() {
			return obdHealthReply{state: "cancelled"}, nil
		}
		data := append([]byte{service}, params...)
		request := msg(0x7df, data...)
		request.TxFlags = 0x40
		var count uint32 = 1
		rc := call(procs["PassThruWriteMsgs"], uintptr(ch), ptr(unsafe.Pointer(&request)), ptr(unsafe.Pointer(&count)), 500)
		if rc != 0 || count != 1 {
			return obdHealthReply{}, fmt.Errorf("OBD service %02X PassThruWriteMsgs: %s (%d), messages=%d", service, statusName(rc), rc, count)
		}
		started := time.Now()
		for time.Since(started) < 1500*time.Millisecond && !stop.Load() {
			var response Msg
			count = 1
			rc = call(procs["PassThruReadMsgs"], uintptr(ch), ptr(unsafe.Pointer(&response)), ptr(unsafe.Pointer(&count)), 100)
			if rc == 9 || rc == 16 {
				continue
			}
			if rc != 0 {
				return obdHealthReply{}, fmt.Errorf("OBD service %02X PassThruReadMsgs: %s (%d)", service, statusName(rc), rc)
			}
			if count == 0 || response.ProtocolID != 6 || response.RxStatus&0x0b != 0 || response.DataSize < 5 || response.DataSize > uint32(len(response.Data)) ||
				response.Data[0] != 0 || response.Data[1] != 0 || response.Data[2] != 7 || response.Data[3] != 0xe8 {
				continue
			}
			body := response.Data[4:response.DataSize]
			if len(body) >= 3 && body[0] == 0x7f && body[1] == service {
				return obdHealthReply{state: "negative", nrc: fmt.Sprintf("%02X", body[2]), latency: time.Since(started).Milliseconds()}, nil
			}
			if len(body) >= 1 && body[0] == service+0x40 {
				return obdHealthReply{state: "response", payload: append([]byte(nil), body[1:]...), latency: time.Since(started).Milliseconds()}, nil
			}
		}
		if stop.Load() {
			return obdHealthReply{state: "cancelled"}, nil
		}
		return obdHealthReply{state: "timeout", latency: time.Since(started).Milliseconds()}, nil
	}

	results := make([]M, 0, 14)
	add := func(name string, service byte, params ...byte) (obdHealthReply, bool, error) {
		reply, err := query(service, params...)
		if err != nil {
			results = append(results, M{"name": name, "service": fmt.Sprintf("%02X", service), "state": "error", "detail": err.Error()})
			return reply, false, err
		}
		row := M{"name": name, "service": fmt.Sprintf("%02X", service), "state": reply.state, "latencyMs": reply.latency}
		if len(params) > 0 {
			row["parameters"] = fmt.Sprintf("% X", params)
		}
		if reply.nrc != "" {
			row["nrc"] = reply.nrc
		}
		if reply.state == "response" {
			row["rawHex"] = strings.ToUpper(hex.EncodeToString(reply.payload))
		}
		results = append(results, row)
		return reply, reply.state == "response", nil
	}

	// Current monitor status and freeze-frame availability are read before codes.
	statusReply, statusOK, err := add("Monitor status and MIL · Mode 01 PID 01", 0x01, 0x01)
	if err != nil {
		return err
	}
	if statusOK {
		a, parseErr := obdhealth.Mode01Data(statusReply.payload, 0x01, 4)
		if parseErr != nil {
			results[len(results)-1]["state"] = "invalid_payload"
		} else {
			mil := a[0]&0x80 != 0
			results[len(results)-1]["milOn"] = mil
			results[len(results)-1]["reportedDTCCount"] = a[0] & 0x7f
			results[len(results)-1]["readinessRaw"] = strings.ToUpper(hex.EncodeToString(a[1:4]))
		}
	}

	freezeMap, freezeOK, err := add("Freeze-frame supported PID bitmap · Mode 02 PID 00 frame 00", 0x02, 0x00, 0x00)
	if err != nil {
		return err
	}
	freezePIDs := []byte{0x02, 0x04, 0x05, 0x0c, 0x0d, 0x0f, 0x11}
	if freezeOK && len(freezeMap.payload) >= 4 {
		bitmap := freezeMap.payload[len(freezeMap.payload)-4:]
		results[len(results)-1]["supportedPIDs"] = "02-20 bitmap " + strings.ToUpper(hex.EncodeToString(bitmap))
		for _, pid := range freezePIDs {
			if !obdhealth.HasPID(bitmap, 0x00, pid) {
				continue
			}
			reply, ok, queryErr := add("Freeze-frame PID "+fmt.Sprintf("%02X", pid)+" frame 00", 0x02, pid, 0x00)
			if queryErr != nil {
				return queryErr
			}
			if ok && len(reply.payload) > 0 && reply.payload[0] != pid {
				results[len(results)-1]["state"] = "invalid_pid_echo"
			}
		}
	} else if freezeOK {
		results[len(results)-1]["state"] = "invalid_length"
	}

	for _, item := range []struct {
		service byte
		name    string
	}{
		{0x03, "Stored DTCs"}, {0x07, "Pending DTCs"}, {0x0a, "Permanent DTCs"},
	} {
		reply, ok, queryErr := add(item.name, item.service)
		if queryErr != nil {
			return queryErr
		}
		if !ok {
			continue
		}
		codes, decodeErr := obdhealth.DecodeCANDTCs(reply.payload)
		row := results[len(results)-1]
		if decodeErr != nil {
			row["state"], row["decodeError"] = "invalid_length", decodeErr.Error()
			continue
		}
		row["dtcs"] = codes
	}

	// Mode 06 monitor test bytes are retained losslessly until test-ID and unit
	// definitions can be tied to a verified vehicle/profile.
	if _, _, err := add("On-board monitor test results · Mode 06 raw", 0x06); err != nil {
		return err
	}
	if stop.Load() {
		emit(M{"event": "obd_health_result", "state": "cancelled", "results": results, "scope": "standard OBD-II responder 0x7E8"})
		return nil
	}
	emit(M{"event": "obd_health_result", "state": "complete", "results": results, "scope": "standard OBD-II responder 0x7E8", "readOnly": true})
	return nil
}
