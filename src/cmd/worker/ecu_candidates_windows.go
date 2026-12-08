package main

import (
	"fmt"
	"sync/atomic"
	"syscall"
	"unsafe"

	"mytoyota/internal/ecumap"
)

func checkECUCandidates(procs map[string]*syscall.Proc, dev uint32, stop *atomic.Bool, plan []ecumap.Candidate) error {
	return ecumap.ExecuteCandidates(plan, func(c ecumap.Candidate) (bool, error) {
		if stop.Load() {
			return true, nil
		}
		result := M{"event": "ecu_candidate", "ecuId": c.ID, "ecu": c.Name, "order": c.Order, "requestCAN": c.RequestCAN, "responseCAN": c.ResponseCAN, "txExt": c.TxExt, "rxExt": c.RxExt, "service": c.Service}
		if c.Service == "" {
			result["state"] = "skipped"
			emit(result)
			return false, nil
		}
		var ch uint32
		rc := call(procs["PassThruConnect"], uintptr(dev), 6, 0, 500000, ptr(unsafe.Pointer(&ch)))
		if rc != 0 {
			result["state"], result["detail"] = "error", statusName(rc)
			emit(result)
			return false, fmt.Errorf("ECU candidate channel: %s (%d)", statusName(rc), rc)
		}
		defer call(procs["PassThruDisconnect"], uintptr(ch))
		request, response := []byte{0x22, 0xf1, 0x81}, []byte{0x62, 0xf1, 0x81}
		if c.Service == "21E2" {
			request, response = []byte{0x21, 0xe2}, []byte{0x61, 0xe2}
		}
		mask, pattern, flow, frame := ecuIdentityMessages(c.Route, request...)
		var filter uint32
		rc = call(procs["PassThruStartMsgFilter"], uintptr(ch), 3, ptr(unsafe.Pointer(&mask)), ptr(unsafe.Pointer(&pattern)), ptr(unsafe.Pointer(&flow)), ptr(unsafe.Pointer(&filter)))
		if rc != 0 {
			result["state"], result["detail"] = "error", statusName(rc)
			emit(result)
			if rc == 8 {
				return false, fmt.Errorf("ECU candidate filter: %s", statusName(rc))
			}
			return false, nil
		}
		answer, err := queryECUFrame(procs, ch, stop, c.Route, pattern, frame, request, response, c.Service)
		if err != nil {
			result["state"], result["detail"] = "error", err.Error()
			emit(result)
			return false, err
		}
		if answer == nil {
			return true, nil
		}
		for _, key := range []string{"nrc", "hex", "latencyMs", "matchedCalibrations"} {
			if v, ok := answer[key]; ok {
				result[key] = v
			}
		}
		state := answer["state"]
		matched, _ := answer["matchedCalibrations"].([]string)
		if state == "reply" {
			state = "unidentified"
			if c.Service == "F181" && len(matched) > 0 {
				state = "confirmed"
			}
		}
		result["state"] = state
		emit(result)
		return state == "confirmed", nil
	})
}
