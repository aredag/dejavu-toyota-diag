package main

import (
	"encoding/hex"
	"fmt"
	"strings"
)

// decodeDiagnosticPayload describes UDS service identifiers without inferring
// a request/response pairing or ECU identity.
func decodeDiagnosticPayload(payload []byte) M {
	if len(payload) == 0 {
		return M{"confidence": "none", "note": "Пустая полезная нагрузка"}
	}
	b := payload
	if b[0] == 0x7f {
		result := M{"confidence": "high", "kind": "negative-response", "sid": "0x7F"}
		if len(b) >= 2 {
			result["rejectedSID"] = fmt.Sprintf("0x%02X", b[1])
		}
		if len(b) >= 3 {
			result["nrc"] = fmt.Sprintf("0x%02X", b[2])
		}
		if len(b) < 3 {
			result["confidence"] = "partial"
		}
		return result
	}
	if b[0] >= 0x41 && b[0] <= 0x7e {
		requestSID := b[0] - 0x40
		result := M{"confidence": "high", "kind": "positive-response", "sid": fmt.Sprintf("0x%02X", b[0]), "requestSID": fmt.Sprintf("0x%02X", requestSID)}
		if (requestSID == 0x22 || requestSID == 0x2e || requestSID == 0x2f || requestSID == 0x31) && len(b) >= 3 {
			result["did"] = fmt.Sprintf("0x%02X%02X", b[1], b[2])
		} else if requestSID == 0x21 && len(b) >= 2 {
			result["localId"] = fmt.Sprintf("0x%02X", b[1])
		}
		return result
	}
	if b[0] == 0x22 && len(b) >= 3 {
		return M{"confidence": "medium", "kind": "request-candidate", "sid": "0x22", "did": fmt.Sprintf("0x%02X%02X", b[1], b[2])}
	}
	return M{"confidence": "low", "kind": "service-candidate", "sid": fmt.Sprintf("0x%02X", b[0])}
}

// unwrapSingleISO15765 decodes only an ISO-TP single frame. Multi-frame
// messages are deliberately left untouched because flow-control context is
// required to reassemble them safely.
func unwrapSingleISO15765(data []byte) ([]byte, string) {
	if len(data) == 0 {
		return nil, "none"
	}
	frameType := data[0] >> 4
	if frameType != 0 {
		return nil, "not-single-frame"
	}
	length := int(data[0] & 0x0f)
	if length == 0 || length > 7 || len(data) < length+1 {
		return nil, "invalid-length"
	}
	return data[1 : 1+length], "single-frame"
}

func traceDecodeHex(value string) M {
	compact := strings.NewReplacer(" ", "", "\t", "", "\r", "", "\n", "", "0x", "", "0X", "").Replace(value)
	if len(compact)%2 != 0 {
		return M{"confidence": "none", "error": "HEX должен содержать целое число байтов"}
	}
	data, err := hex.DecodeString(compact)
	if err != nil {
		return M{"confidence": "none", "error": "Некорректный HEX"}
	}
	payload, state := unwrapSingleISO15765(data)
	if state == "single-frame" {
		result := decodeDiagnosticPayload(payload)
		result["transport"] = state
		return result
	}
	if state == "invalid-length" {
		return M{"confidence": "none", "transport": state, "error": "Длина ISO-TP кадра некорректна"}
	}
	result := decodeDiagnosticPayload(data)
	result["transport"] = "not-decoded"
	if state == "not-single-frame" {
		result["note"] = "ISO-TP multi-frame/flow-control не объединяется без контекста трассы"
	}
	return result
}
