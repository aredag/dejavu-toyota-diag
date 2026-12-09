package obdhealth

import "fmt"

// DecodeDTCs decodes the two-byte SAE J2012 DTC representation used by OBD-II.
// An incomplete trailing byte is retained by the caller as raw data, not guessed.
func DecodeDTCs(data []byte) ([]string, error) {
	if len(data)%2 != 0 {
		return nil, fmt.Errorf("DTC payload has odd length %d", len(data))
	}
	prefixes := "PCBU"
	codes := make([]string, 0, len(data)/2)
	for i := 0; i < len(data); i += 2 {
		a, b := data[i], data[i+1]
		if a == 0 && b == 0 {
			continue
		}
		prefix := prefixes[(a>>6)&3]
		first := (a >> 4) & 3
		codes = append(codes, fmt.Sprintf("%c%d%X%X%X", prefix, first, a&0x0f, b>>4, b&0x0f))
	}
	return codes, nil
}

// HasPID checks an OBD support bitmap. The first byte in data corresponds to
// the next PID after basePID; its most significant bit represents basePID+1.
func HasPID(data []byte, basePID, pid byte) bool {
	if pid <= basePID || int(pid-basePID) > len(data)*8 || int(pid-basePID) > 0x20-(int(basePID)%0x20) {
		return false
	}
	offset := pid - basePID - 1
	return data[offset/8]&(1<<(7-offset%8)) != 0
}
