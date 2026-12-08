package main

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

func TestEngineeringDDBTable(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "data", "research", "ddb")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	raw := make([]byte, 44)
	copy(raw[10:], "DiagTool DataCtrl")
	binary.LittleEndian.PutUint32(raw[40:], 44)
	header := make([]byte, 10)
	binary.LittleEndian.PutUint16(header, 1)
	binary.LittleEndian.PutUint32(header[2:], 2)
	binary.LittleEndian.PutUint32(header[6:], 4)
	raw = append(raw, header...)
	raw = append(raw, 1, 2, 3, 4)
	if err := os.WriteFile(filepath.Join(dir, "Engine_P5.ddb"), raw, 0600); err != nil {
		t.Fatal(err)
	}
	result, err := engineeringDDBTable(root, "Engine_P5.ddb", "1")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(result["data"].([]byte), []byte{1, 2, 3, 4}) {
		t.Fatal("table bytes changed")
	}
	whole, err := engineeringDDBTable(root, "Engine_P5.ddb", "0")
	if err != nil || !bytes.Equal(whole["data"].([]byte), raw) {
		t.Fatal("whole file bytes changed")
	}
	if _, err := engineeringDDBTable(root, "../Engine_P5.ddb", "1"); err == nil {
		t.Fatal("path outside allowlist accepted")
	}
}
func TestEngineeringRowsDirectionAndAttribution(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "data", "raw", "gtsr")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	f, err := z.Create("com_test.log")
	if err != nil {
		t.Fatal(err)
	}
	csv := "Year,Month,Day,Hour,Min,Sec,mSec,Content\n2026,12,6,14,00,00,001,\"Msg[ 0] 6:ISO15765. 7 bytes. TxF=0x00000040\"\n2026,12,6,14,00,00,002,\\__ 00 00 07 00 22 F1 81\n2026,12,6,14,00,00,003,\"Msg[ 0] 6:ISO15765. Actual data 7 of 7 bytes. RxS=0x00000000\"\n2026,12,6,14,00,00,004,\\__ 00 00 07 08 62 F1 81\n2026,12,6,14,00,00,005,1.0s 1:ERR_DEVICE_NOT_CONNECTED\n2026,12,6,14,00,00,006,\"Msg[ 0] 6:ISO15765. Actual data 7 of 9 bytes. RxS=0x00000000\"\n2026,12,6,14,00,00,007,\\__ 00 00 07 08 62 F1 81\n"
	if _, err = f.Write([]byte(csv)); err != nil {
		t.Fatal(err)
	}
	if err = z.Close(); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(dir, "test.gtsr"), buf.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	rows, err := engineeringRows(root, "gtsr", "test.gtsr", "", "", "372", "", "frame", "", "", 0)
	if err != nil {
		t.Fatal(err)
	}
	if rows["total"].(int) != 2 {
		t.Fatalf("want tx and rx for Engine, got %#v", rows)
	}
	found := rows["rows"].([]M)
	if found[0]["direction"] != "tx" || found[1]["direction"] != "rx" {
		t.Fatalf("wrong direction: %#v", found)
	}
	errors, err := engineeringRows(root, "gtsr", "test.gtsr", "", "", "", "", "", "error", "vci", 0)
	if err != nil || errors["total"].(int) != 1 {
		t.Fatalf("VCI error filter: %#v %v", errors, err)
	}
	if engineeringMatchesECU(M{"hex": "00 00 07 08 62 F1 81", "direction": "rx", "addressingKnown": false, "extendedAddressing": false}, "372") {
		t.Fatal("attributed a frame with unknown flags")
	}
	if engineeringMatchesECU(M{"hex": "00 00 07 08 62 F1 81", "direction": "rx", "addressingKnown": true, "extendedAddressing": true}, "372") {
		t.Fatal("accepted extended addressing for a normal route")
	}
	if !engineeringMatchesECU(M{"sourceKind": "j2534", "ecuId": float64(148)}, "148") {
		t.Fatal("explicit J2534 ECU ID was not matched")
	}
	if engineeringMatchesECU(M{"sourceKind": "j2534", "ecuId": nil}, "148") {
		t.Fatal("J2534 event without ECU ID was attributed")
	}
	if engineeringMatchesECU(M{"hex": "00 00 07 08 62 F1 81", "direction": "unknown"}, "372") {
		t.Fatal("attributed unknown direction")
	}
}
