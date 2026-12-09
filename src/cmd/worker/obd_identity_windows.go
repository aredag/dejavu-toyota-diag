//go:build windows

package main

import (
	"fmt"
	"mytoyota/internal/obdidentity"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

type mode09Reply struct {
	payload []byte
	state   string
	nrc     string
}

func readOBDIdentification(procs map[string]*syscall.Proc, ch uint32, stop *atomic.Bool) error {
	query := func(pid byte) (mode09Reply, error) {
		if stop.Load() {
			return mode09Reply{state: "cancelled"}, nil
		}
		request := msg(0x7df, 0x09, pid)
		request.TxFlags = 0x40
		var count uint32 = 1
		rc := call(procs["PassThruWriteMsgs"], uintptr(ch), ptr(unsafe.Pointer(&request)), ptr(unsafe.Pointer(&count)), 500)
		if rc != 0 || count != 1 {
			return mode09Reply{}, fmt.Errorf("Mode 09 PID %02X PassThruWriteMsgs: %s (%d), messages=%d", pid, statusName(rc), rc, count)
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
				return mode09Reply{}, fmt.Errorf("Mode 09 PID %02X PassThruReadMsgs: %s (%d)", pid, statusName(rc), rc)
			}
			if count == 0 || response.ProtocolID != 6 || response.RxStatus&0x0b != 0 || response.DataSize < 7 || response.DataSize > uint32(len(response.Data)) ||
				response.Data[0] != 0 || response.Data[1] != 0 || response.Data[2] != 7 || response.Data[3] != 0xe8 {
				continue
			}
			body := response.Data[4:response.DataSize]
			if len(body) >= 3 && body[0] == 0x7f && body[1] == 0x09 {
				return mode09Reply{state: "negative", nrc: fmt.Sprintf("%02X", body[2])}, nil
			}
			if len(body) >= 2 && body[0] == 0x49 && body[1] == pid {
				return mode09Reply{state: "response", payload: append([]byte(nil), body...)}, nil
			}
		}
		if stop.Load() {
			return mode09Reply{state: "cancelled"}, nil
		}
		return mode09Reply{state: "timeout"}, nil
	}

	result := M{
		"event": "obd_identity_result", "status": "candidate_not_decoded", "responseCAN": "0x7E8",
		"supportedPIDs": []string{}, "vinStatus": "not_checked", "calibrationStatus": "not_checked", "cvnStatus": "not_checked",
		"calibrationIDs": []string{}, "cvns": []string{},
	}
	bitmapReply, err := query(0x00)
	if err != nil {
		return err
	}
	if bitmapReply.state != "response" {
		result["status"] = "support_bitmap_" + bitmapReply.state
		if bitmapReply.nrc != "" {
			result["supportNRC"] = bitmapReply.nrc
		}
		emit(result)
		return nil
	}
	bitmap, err := obdidentity.SupportedPIDs(bitmapReply.payload[2:])
	if err != nil {
		result["status"] = "invalid_support_bitmap"
		emit(result)
		return nil
	}
	supported := make([]string, 0, len(bitmap))
	for _, pid := range bitmap {
		supported = append(supported, fmt.Sprintf("%02X", pid))
	}
	result["supportedPIDs"] = supported
	result["status"] = "candidate_not_decoded"

	if obdidentity.HasPID(bitmap, 0x02) {
		reply, queryErr := query(0x02)
		if queryErr != nil {
			return queryErr
		}
		result["vinStatus"] = reply.state
		if reply.state == "negative" {
			result["vinNRC"] = reply.nrc
		} else if reply.state == "response" {
			vin, parseErr := obdidentity.VIN(reply.payload)
			if parseErr != nil {
				result["vinStatus"] = "invalid_response"
			} else {
				result["vin"] = vin // The app process stores this only in a private local file.
				result["vinStatus"] = "received"
			}
		}
	} else {
		result["vinStatus"] = "unsupported"
	}

	if obdidentity.HasPID(bitmap, 0x04) {
		reply, queryErr := query(0x04)
		if queryErr != nil {
			return queryErr
		}
		result["calibrationStatus"] = reply.state
		if reply.state == "negative" {
			result["calibrationNRC"] = reply.nrc
		} else if reply.state == "response" {
			values, parseErr := obdidentity.CalibrationIDs(reply.payload)
			if parseErr != nil {
				result["calibrationStatus"] = "invalid_response"
			} else {
				result["calibrationIDs"] = values
				result["calibrationStatus"] = "received"
			}
		}
	} else {
		result["calibrationStatus"] = "unsupported"
	}

	if obdidentity.HasPID(bitmap, 0x06) {
		reply, queryErr := query(0x06)
		if queryErr != nil {
			return queryErr
		}
		result["cvnStatus"] = reply.state
		if reply.state == "negative" {
			result["cvnNRC"] = reply.nrc
		} else if reply.state == "response" {
			values, parseErr := obdidentity.CVNs(reply.payload)
			if parseErr != nil {
				result["cvnStatus"] = "invalid_response"
			} else {
				result["cvns"] = values
				result["cvnStatus"] = "received"
			}
		}
	} else {
		result["cvnStatus"] = "unsupported"
	}

	if result["vinStatus"] == "received" || result["calibrationStatus"] == "received" || result["cvnStatus"] == "received" {
		result["status"] = "candidate_data_received"
	}
	emit(result)
	return nil
}
