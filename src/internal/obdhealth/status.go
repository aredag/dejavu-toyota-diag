package obdhealth

import "fmt"

// Mode01Data removes the PID echo from a positive Mode 01 response payload.
func Mode01Data(payload []byte, pid byte, size int) ([]byte, error) {
	if len(payload) != size+1 || payload[0] != pid {
		return nil, fmt.Errorf("invalid Mode 01 PID %02X payload", pid)
	}
	return payload[1:], nil
}

// DecodeCANDTCs handles the ISO 15765 response count byte followed by DTC pairs.
func DecodeCANDTCs(payload []byte) ([]string, error) {
	if len(payload) == 0 {
		return nil, fmt.Errorf("missing DTC count")
	}
	n := int(payload[0])
	if len(payload) < 1+2*n {
		return nil, fmt.Errorf("DTC count exceeds payload length")
	}
	for _, b := range payload[1+2*n:] {
		if b != 0 {
			return nil, fmt.Errorf("unexpected trailing DTC data")
		}
	}
	return DecodeDTCs(payload[1 : 1+2*n])
}
