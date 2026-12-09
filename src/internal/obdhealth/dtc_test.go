package obdhealth

import (
	"reflect"
	"testing"
)

func TestDecodeDTCs(t *testing.T) {
	codes, err := DecodeDTCs([]byte{0x00, 0x00, 0x01, 0x23, 0x80, 0x01, 0xc1, 0xab})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"P0123", "B0001", "U01AB"}
	if !reflect.DeepEqual(codes, want) {
		t.Fatalf("DecodeDTCs() = %v, want %v", codes, want)
	}
}

func TestDecodeDTCsRejectsOddPayload(t *testing.T) {
	if _, err := DecodeDTCs([]byte{0x01}); err == nil {
		t.Fatal("DecodeDTCs() accepted an incomplete DTC pair")
	}
}

func TestHasPID(t *testing.T) {
	bitmap := []byte{0x80, 0x80, 0, 0}
	for _, pid := range []byte{1, 9} {
		if !HasPID(bitmap, 0, pid) {
			t.Errorf("HasPID(% X, 0, %02X) = false, want true", bitmap, pid)
		}
	}
	if HasPID(bitmap, 0, 2) || HasPID(bitmap, 0, 33) {
		t.Fatal("HasPID() reported an unset or out-of-range PID as supported")
	}
}
