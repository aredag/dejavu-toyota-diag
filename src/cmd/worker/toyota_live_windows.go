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
