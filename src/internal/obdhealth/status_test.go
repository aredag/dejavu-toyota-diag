package obdhealth

import "testing"

func TestMode01Data(t *testing.T) {
	data, err := Mode01Data([]byte{1, 0, 7, 0xe5, 0}, 1, 4)
	if err != nil || data[0] != 0 {
		t.Fatalf("status: %x %v", data, err)
	}
	for _, p := range [][]byte{nil, {1, 0}, {2, 0, 7, 0xe5, 0}} {
		if _, err := Mode01Data(p, 1, 4); err == nil {
			t.Fatalf("accepted %x", p)
		}
	}
}

func TestDecodeCANDTCs(t *testing.T) {
	for _, tc := range []struct {
		data  []byte
		count int
		valid bool
	}{
		{[]byte{0}, 0, true}, {[]byte{1, 0x01, 0x23}, 1, true},
		{[]byte{1, 0x01}, 0, false}, {[]byte{0, 1}, 0, false}, {nil, 0, false},
	} {
		codes, err := DecodeCANDTCs(tc.data)
		if (err == nil) != tc.valid || (tc.valid && len(codes) != tc.count) {
			t.Fatalf("%x: %v %v", tc.data, codes, err)
		}
	}
}
