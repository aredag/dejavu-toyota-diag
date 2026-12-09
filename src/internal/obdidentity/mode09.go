// Package obdidentity parses the standard, read-only OBD-II Mode 09 identity PIDs.
package obdidentity

import (
	"encoding/hex"
	"fmt"
	"strings"
)

// SupportedPIDs expands the Mode 09 PID 00 support bitmap for PIDs 01 through 20.
func SupportedPIDs(bitmap []byte) ([]byte, error) {
	if len(bitmap) < 4 {
		return nil, fmt.Errorf("Mode 09 support bitmap must contain four bytes")
	}
	bits := uint32(bitmap[0])<<24 | uint32(bitmap[1])<<16 | uint32(bitmap[2])<<8 | uint32(bitmap[3])
	var supported []byte
	for pid := byte(1); pid <= 32; pid++ {
		if bits&(1<<(32-pid)) != 0 {
			supported = append(supported, pid)
		}
	}
	return supported, nil
}

func HasPID(supported []byte, pid byte) bool {
	for _, candidate := range supported {
		if candidate == pid {
			return true
		}
	}
	return false
}

func responseData(response []byte, pid byte) ([]byte, error) {
	if len(response) < 2 || response[0] != 0x49 || response[1] != pid {
		return nil, fmt.Errorf("unexpected Mode 09 response for PID %02X", pid)
	}
	return response[2:], nil
}

// VIN decodes a positive 09 02 response and accepts its optional one-message count.
func VIN(response []byte) (string, error) {
	data, err := responseData(response, 0x02)
	if err != nil {
		return "", err
	}
	if len(data) == 18 && data[0] == 1 {
		data = data[1:]
	}
	if len(data) != 17 {
		return "", fmt.Errorf("VIN response has %d bytes; expected 17", len(data))
	}
	vin := string(data)
	if err := ValidateVIN(vin); err != nil {
		return "", err
	}
	return vin, nil
}

func ValidateVIN(vin string) error {
	if len(vin) != 17 {
		return fmt.Errorf("VIN must contain 17 characters")
	}
	for _, value := range []byte(vin) {
		if !((value >= 'A' && value <= 'H') || (value >= 'J' && value <= 'N') ||
			(value >= 'P' && value <= 'R') || (value >= 'S' && value <= 'Z') ||
			(value >= '0' && value <= '9')) {
			return fmt.Errorf("VIN contains an invalid character")
		}
	}
	return nil
}

// CalibrationIDs decodes fixed-width 16-byte CALID records from a 09 04 response.
func CalibrationIDs(response []byte) ([]string, error) {
	data, err := responseData(response, 0x04)
	if err != nil {
		return nil, err
	}
	count := 0
	if len(data) > 0 && data[0] > 0 && data[0] <= 16 && len(data)-1 >= int(data[0])*16 {
		count = int(data[0])
		data = data[1:]
	} else if len(data)%16 == 0 {
		count = len(data) / 16
	} else {
		return nil, fmt.Errorf("CALID response length is not a whole number of records")
	}
	if count == 0 {
		return nil, fmt.Errorf("CALID response contains no records")
	}
	values := make([]string, 0, count)
	for i := 0; i < count; i++ {
		record := data[i*16 : (i+1)*16]
		value, err := printableRecord(record)
		if err != nil {
			return nil, fmt.Errorf("CALID %d: %w", i+1, err)
		}
		values = append(values, value)
	}
	return values, nil
}

// CVNs decodes fixed-width four-byte verification-number records from a 09 06 response.
func CVNs(response []byte) ([]string, error) {
	data, err := responseData(response, 0x06)
	if err != nil {
		return nil, err
	}
	count := 0
	if len(data) > 0 && data[0] > 0 && data[0] <= 16 && len(data)-1 == int(data[0])*4 {
		count = int(data[0])
		data = data[1:]
	} else if len(data) > 0 && len(data)%4 == 0 {
		count = len(data) / 4
	} else {
		return nil, fmt.Errorf("CVN response length is not a whole number of records")
	}
	values := make([]string, 0, count)
	for i := 0; i < count; i++ {
		values = append(values, strings.ToUpper(hex.EncodeToString(data[i*4:(i+1)*4])))
	}
	if len(values) == 0 {
		return nil, fmt.Errorf("CVN response contains no records")
	}
	return values, nil
}

func printableRecord(record []byte) (string, error) {
	end := len(record)
	for end > 0 && (record[end-1] == 0 || record[end-1] == ' ') {
		end--
	}
	if end == 0 {
		return "", fmt.Errorf("record is empty")
	}
	for _, value := range record[:end] {
		if value < 0x20 || value > 0x7e {
			return "", fmt.Errorf("record is not printable ASCII")
		}
	}
	return string(record[:end]), nil
}

func MaskVIN(vin string) string {
	if len(vin) < 4 {
		return ""
	}
	return strings.Repeat("•", len(vin)-4) + vin[len(vin)-4:]
}
