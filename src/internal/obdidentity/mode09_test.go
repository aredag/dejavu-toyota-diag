package obdidentity

import (
	"bytes"
	"testing"
)

func TestSupportedPIDs(t *testing.T) {
	got, err := SupportedPIDs([]byte{0x54, 0, 0, 0})
	if err != nil {
		t.Fatal(err)
	}
	for _, pid := range []byte{2, 4, 6} {
		if !HasPID(got, pid) {
			t.Errorf("PID %02X should be supported: % X", pid, got)
		}
	}
	if HasPID(got, 1) || HasPID(got, 5) {
		t.Fatalf("unexpected supported PID list: % X", got)
	}
	if _, err := SupportedPIDs([]byte{0, 0, 0}); err == nil {
		t.Fatal("short bitmap was accepted")
	}
}

func TestVINResponseAndMask(t *testing.T) {
	vinBytes := []byte("1HGCM82633A004352")
	response := append([]byte{0x49, 0x02, 0x01}, vinBytes...)
	got, err := VIN(response)
	if err != nil || got != string(vinBytes) {
		t.Fatalf("VIN=%q err=%v", got, err)
	}
	if masked := MaskVIN(got); masked != "•••••••••••••4352" {
		t.Fatalf("masked VIN=%q", masked)
	}
	invalid := append([]byte{}, response...)
	invalid[3] = 'I'
	if _, err := VIN(invalid); err == nil {
		t.Fatal("invalid VIN character was accepted")
	}
	if _, err := VIN(append([]byte{0x49, 0x02}, bytes.Repeat([]byte{'A'}, 16)...)); err == nil {
		t.Fatal("short VIN was accepted")
	}
}

func TestCalibrationIDsAndCVNs(t *testing.T) {
	first, second := []byte("CALIBRATION-0001"), []byte("CALIBRATION-0002")
	if len(first) != 16 || len(second) != 16 {
		t.Fatal("bad test CALID fixture")
	}
	calResponse := append([]byte{0x49, 0x04, 0x02}, first...)
	calResponse = append(calResponse, second...)
	cal, err := CalibrationIDs(calResponse)
	if err != nil || len(cal) != 2 || cal[0] != string(first) || cal[1] != string(second) {
		t.Fatalf("CALIDs=%v err=%v", cal, err)
	}
	cvn, err := CVNs([]byte{0x49, 0x06, 0x02, 0x01, 0x02, 0x03, 0x04, 0xA0, 0xB0, 0xC0, 0xD0})
	if err != nil || len(cvn) != 2 || cvn[0] != "01020304" || cvn[1] != "A0B0C0D0" {
		t.Fatalf("CVNs=%v err=%v", cvn, err)
	}
	if _, err := CalibrationIDs([]byte{0x49, 0x04, 0x02, 'x'}); err == nil {
		t.Fatal("malformed CALID records were accepted")
	}
	if _, err := CVNs([]byte{0x49, 0x06, 0x01, 0x01}); err == nil {
		t.Fatal("short CVN record was accepted")
	}
}
