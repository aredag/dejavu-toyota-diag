package main

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"mytoyota/internal/ecumap"
)

const engineRequestID = 0x700
const engineResponseID = 0x708

// Requests and expected data lengths observed in all three stored GTS+ transport logs.
var engineReads = []struct {
	did   uint16
	bytes int
}{
	{0x0100, 32}, {0x0101, 32}, {0x0103, 4}, {0x1000, 32}, {0x1f00, 32},
}

// scanToyotaECUs checks each route in the curated local GTSR catalog with one
// read-only ECU identification request (UDS ReadDataByIdentifier F181).
// A catalog row is only a route candidate; a response is session evidence.
func scanToyotaECUs(procs map[string]*syscall.Proc, dev uint32, stop *atomic.Bool) error {
	routes := ecumap.Routes()
	emit(M{"event": "toyota_scan_start", "routeCount": len(routes), "service": "22 F1 81", "source": ecumap.Source, "channelPolicy": "one persistent J2534 channel"})
	var ch uint32
	code := call(procs["PassThruConnect"], uintptr(dev), 6, 0, 500000, ptr(unsafe.Pointer(&ch)))
	if code != 0 {
		return fmt.Errorf("Toyota ECU scan PassThruConnect: %s (%d)", statusName(code), code)
	}
	defer call(procs["PassThruDisconnect"], uintptr(ch))
	for index, route := range routes {
		if stop.Load() {
			emit(M{"event": "toyota_scan_cancelled", "checked": index, "routeCount": len(routes), "source": ecumap.Source})
			return nil
		}
		result := M{"event": "toyota_frame", "ecu": route.Name, "ecuId": route.ID, "did": "F181", "requestCAN": "0x" + route.RequestCAN, "responseCAN": "0x" + route.ResponseCAN, "state": "timeout", "catalogSource": ecumap.Source, "scanIndex": index + 1, "scanTotal": len(routes), "attempts": 1}
		if route.TxExt != nil {
			result["requestExt"] = fmt.Sprintf("0x%02X", *route.TxExt)
		}
		if route.RxExt != nil {
			result["responseExt"] = fmt.Sprintf("0x%02X", *route.RxExt)
		}
		mask, pattern, flow, frame := ecuIdentityMessages(route)
		var filter uint32
		code = call(procs["PassThruStartMsgFilter"], uintptr(ch), 3, ptr(unsafe.Pointer(&mask)), ptr(unsafe.Pointer(&pattern)), ptr(unsafe.Pointer(&flow)), ptr(unsafe.Pointer(&filter)))
		if code != 0 {
			result["state"], result["detail"] = "filter_error", statusName(code)
			emit(result)
			if code == 8 {
				return fmt.Errorf("Toyota ECU scan VCI disconnected while adding filter for %s", route.Name)
			}
			// A route-specific filter failure is recorded and does not prevent
			// attempts against the remaining catalog routes.
			time.Sleep(100 * time.Millisecond)
			continue
		}
		answer, err := queryECUFrame(procs, ch, stop, route, pattern, frame, []byte{0x22, 0xf1, 0x81}, []byte{0x62, 0xf1, 0x81}, "F181")
		if err == nil && answer != nil && answer["state"] == "timeout" && !stop.Load() {
			result["attempts"] = 2
			result["firstAttemptLatencyMs"] = answer["latencyMs"]
			result["retryReason"] = "no-response; retried on the same J2534 channel"
			time.Sleep(500 * time.Millisecond)
			answer, err = queryECUFrame(procs, ch, stop, route, pattern, frame, []byte{0x22, 0xf1, 0x81}, []byte{0x62, 0xf1, 0x81}, "F181")
		}
		stopCode := call(procs["PassThruStopMsgFilter"], uintptr(ch), uintptr(filter))
		if stopCode != 0 {
			result["state"], result["detail"] = "filter_cleanup_error", statusName(stopCode)
			emit(result)
			return fmt.Errorf("Toyota ECU scan could not remove response filter for %s: %s (%d)", route.Name, statusName(stopCode), stopCode)
		}
		if err != nil {
			result["state"], result["detail"] = "error", err.Error()
			emit(result)
			if strings.Contains(err.Error(), "ERR_DEVICE_NOT_CONNECTED") {
				return fmt.Errorf("Toyota ECU scan stopped because the VCI disconnected: %w", err)
			}
			time.Sleep(100 * time.Millisecond)
			continue
		}
		if answer == nil {
			if stop.Load() {
				emit(M{"event": "toyota_scan_cancelled", "checked": index, "routeCount": len(routes), "source": ecumap.Source})
			}
			return nil
		}
		for _, key := range []string{"state", "nrc", "hex", "bytes", "latencyMs", "matchedCalibrations"} {
			if value, ok := answer[key]; ok {
				result[key] = value
			}
		}
		if answer["state"] == "reply" {
			if matches, ok := answer["matchedCalibrations"].([]string); ok && len(matches) > 0 {
				result["state"] = "confirmed"
			} else {
				result["state"] = "unidentified"
			}
		}
		emit(result)
		if stop.Load() {
			emit(M{"event": "toyota_scan_cancelled", "checked": index + 1, "routeCount": len(routes), "source": ecumap.Source})
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	emit(M{"event": "toyota_scan_complete", "routeCount": len(routes), "source": ecumap.Source, "channelPolicy": "one persistent J2534 channel"})
	return nil
}

func readToyotaEngine(procs map[string]*syscall.Proc, ch uint32, stop *atomic.Bool) error {
	for !stop.Load() {
		for _, item := range engineReads {
			if stop.Load() {
				return nil
			}
			request := msg(engineRequestID, 0x22, byte(item.did>>8), byte(item.did))
			request.TxFlags = 0x40
			var count uint32 = 1
			code := call(procs["PassThruWriteMsgs"], uintptr(ch), ptr(unsafe.Pointer(&request)), ptr(unsafe.Pointer(&count)), 500)
			if code != 0 || count != 1 {
				return fmt.Errorf("Toyota Engine read DID %04X: PassThruWriteMsgs: %s (%d), messages=%d", item.did, statusName(code), code, count)
			}
			start := time.Now()
			result := M{"event": "toyota_frame", "ecu": "Engine", "did": fmt.Sprintf("%04X", item.did), "requestCAN": "0x700", "responseCAN": "0x708", "state": "timeout"}
			for time.Since(start) < 1200*time.Millisecond && !stop.Load() {
				var response Msg
				count = 1
				code = call(procs["PassThruReadMsgs"], uintptr(ch), ptr(unsafe.Pointer(&response)), ptr(unsafe.Pointer(&count)), 100)
				if code == 9 || code == 16 {
					continue
				}
				if code != 0 {
					return fmt.Errorf("Toyota Engine read DID %04X: PassThruReadMsgs: %s (%d)", item.did, statusName(code), code)
				}
				if count == 0 || response.ProtocolID != 6 || response.RxStatus&0x8b != 0 || response.DataSize < 7 || response.DataSize > 4128 ||
					!bytes.Equal(response.Data[:4], []byte{0, 0, 7, 8}) {
					continue
				}
				body := response.Data[4:response.DataSize]
				if body[0] == 0x7f && body[1] == 0x22 {
					if body[2] == 0x78 {
						continue
					}
					result["state"], result["nrc"] = "negative", fmt.Sprintf("%02X", body[2])
					break
				}
				if body[0] != 0x62 || body[1] != byte(item.did>>8) || body[2] != byte(item.did) {
					continue
				}
				payload := body[3:]
				result["state"], result["bytes"], result["expectedBytes"], result["hex"] = "reply", len(payload), item.bytes, strings.ToUpper(hex.EncodeToString(payload))
				if len(payload) != item.bytes {
					result["state"] = "unexpected_length"
				}
				break
			}
			if stop.Load() {
				return nil
			}
			result["latencyMs"] = time.Since(start).Milliseconds()
			emit(result)
			if result["state"] == "negative" {
				return fmt.Errorf("Toyota Engine rejected read DID %04X (NRC %v)", item.did, result["nrc"])
			}
			// Hardware test path stays deliberately conservative and stops after the first timeout.
			if result["state"] != "reply" {
				return fmt.Errorf("Toyota Engine DID %04X: %v", item.did, result["state"])
			}
			time.Sleep(500 * time.Millisecond)
		}
		time.Sleep(time.Second)
	}
	return nil
}
