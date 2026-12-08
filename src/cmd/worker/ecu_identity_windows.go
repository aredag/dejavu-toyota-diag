package main

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"mytoyota/internal/ecumap"
)

func ecuIdentityMessages(route ecumap.Route, request ...byte) (Msg, Msg, Msg, Msg) {
	if len(request) == 0 {
		request = []byte{0x22, 0xf1, 0x81}
	}
	tx, _ := strconv.ParseUint(route.RequestCAN, 16, 32)
	rx, _ := strconv.ParseUint(route.ResponseCAN, 16, 32)
	mask, pattern, flow := msg(0xffffffff), msg(uint32(rx)), msg(uint32(tx))
	frame := msg(uint32(tx), request...)
	flags := uint32(0x40)
	if route.TxExt != nil && route.RxExt != nil {
		flags |= 0x80
		mask, pattern, flow = msg(0xffffffff, 0xff), msg(uint32(rx), *route.RxExt), msg(uint32(tx), *route.TxExt)
		frame = msg(uint32(tx), append([]byte{*route.TxExt}, request...)...)
	}
	mask.TxFlags, pattern.TxFlags, flow.TxFlags, frame.TxFlags = flags, flags, flags, flags
	return mask, pattern, flow, frame
}

func queryECUIdentity(procs map[string]*syscall.Proc, ch uint32, stop *atomic.Bool, route ecumap.Route, pattern, frame Msg) error {
	result, err := queryECUFrame(procs, ch, stop, route, pattern, frame, []byte{0x22, 0xf1, 0x81}, []byte{0x62, 0xf1, 0x81}, "F181")
	if result != nil {
		emit(result)
	}
	return err
}
func queryECUFrame(procs map[string]*syscall.Proc, ch uint32, stop *atomic.Bool, route ecumap.Route, pattern, frame Msg, request, positive []byte, label string) (M, error) {
	if stop.Load() {
		return nil, nil
	}
	var n uint32 = 1
	code := call(procs["PassThruWriteMsgs"], uintptr(ch), ptr(unsafe.Pointer(&frame)), ptr(unsafe.Pointer(&n)), 500)
	if code != 0 || n != 1 {
		return nil, fmt.Errorf("ECU %s ReadDataByIdentifier: %s (%d)", route.Name, statusName(code), code)
	}
	begin := time.Now()
	event := M{"event": "toyota_frame", "ecu": route.Name, "ecuId": route.ID, "did": label, "state": "timeout"}
	offset := int(pattern.DataSize)
	for time.Since(begin) < 1500*time.Millisecond && !stop.Load() {
		var res Msg
		n = 1
		code = call(procs["PassThruReadMsgs"], uintptr(ch), ptr(unsafe.Pointer(&res)), ptr(unsafe.Pointer(&n)), 100)
		if code == 9 || code == 16 {
			continue
		}
		if code != 0 {
			return nil, fmt.Errorf("ECU %s PassThruReadMsgs: %s (%d)", route.Name, statusName(code), code)
		}
		if n == 0 || res.ProtocolID != 6 || res.RxStatus&0x0b != 0 || res.DataSize < uint32(offset+3) || res.DataSize > 4128 ||
			!bytes.Equal(res.Data[:offset], pattern.Data[:offset]) || (res.RxStatus&0x80 != 0) != (offset == 5) {
			continue
		}
		body := res.Data[offset:res.DataSize]
		if body[0] == 0x7f && body[1] == request[0] {
			if body[2] == 0x78 {
				continue
			}
			event["state"], event["nrc"] = "negative", fmt.Sprintf("%02X", body[2])
			break
		}
		if len(body) < len(positive) || !bytes.Equal(body[:len(positive)], positive) {
			continue
		}
		payload := body[len(positive):]
		matched := []string{}
		for _, calibration := range route.Calibrations {
			if bytes.Contains(payload, []byte(calibration)) {
				matched = append(matched, calibration)
			}
		}
		event["state"], event["bytes"], event["hex"], event["matchedCalibrations"] = "reply", len(payload), strings.ToUpper(hex.EncodeToString(payload)), matched
		break
	}
	if stop.Load() {
		return nil, nil
	}
	event["latencyMs"] = time.Since(begin).Milliseconds()
	return event, nil
}
