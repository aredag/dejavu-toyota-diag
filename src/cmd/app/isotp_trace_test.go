package main

import "testing"

func TestOfflineISOTPReassemblesExplicitStreamAndDecodesUDS(t *testing.T) {
	result, err := parseOfflineISOTPTrace([]offlineISOTPFrame{
		{CANID: "7E8", Direction: "RX", Data: "10 0A 62 F1 81 01 02 03"},
		{CANID: "0x7E8", Direction: "rx", Data: "21 04 05 06 07 08 09"},
	})
	if err != nil {
		t.Fatal(err)
	}
	streams := result["streams"].([]M)
	messages := streams[0]["messages"].([]M)
	if result["messageCount"] != 1 || result["incompleteCount"] != 0 || messages[0]["status"] != "complete" {
		t.Fatalf("unexpected reassembly status: %#v", result)
	}
	if messages[0]["payload"] != "62F18101020304050607" || messages[0]["frames"].([]int)[1] != 2 {
		t.Fatalf("wrong payload or source frames: %#v", messages[0])
	}
	if obj(messages[0]["uds"])["did"] != "0xF181" || result["txPerformed"] != false {
		t.Fatalf("UDS decode or safety marker missing: %#v", messages[0])
	}
}

func TestOfflineISOTPReportsIncompleteAndSequenceMismatch(t *testing.T) {
	result, err := parseOfflineISOTPTrace([]offlineISOTPFrame{
		{CANID: "7E8", Direction: "RX", Data: "10 0A 62 F1 81 01 02 03"},
		{CANID: "7E8", Direction: "RX", Data: "22 04 05 06 07 08 09"},
	})
	if err != nil {
		t.Fatal(err)
	}
	streams := result["streams"].([]M)
	messages := streams[0]["messages"].([]M)
	if result["incompleteCount"] != 1 || messages[0]["reason"] != "sequence-mismatch" || messages[0]["status"] != "incomplete" {
		t.Fatalf("sequence gap was not reported: %#v", result)
	}

	result, err = parseOfflineISOTPTrace([]offlineISOTPFrame{{CANID: "7E8", Direction: "RX", Data: "10 0A 62 F1 81 01 02 03"}})
	if err != nil || result["incompleteCount"] != 1 {
		t.Fatalf("truncated trace should remain visible as incomplete: %#v %v", result, err)
	}
}

func TestOfflineISOTPSeparatesDirectionsAndShowsFlowControl(t *testing.T) {
	result, err := parseOfflineISOTPTrace([]offlineISOTPFrame{
		{CANID: "7E8", Direction: "RX", Data: "10 0A 62 F1 81 01 02 03"},
		{CANID: "7E8", Direction: "TX", Data: "30 00 00"},
		{CANID: "7E8", Direction: "TX", Data: "21 04 05 06 07 08 09"},
	})
	if err != nil {
		t.Fatal(err)
	}
	streams := result["streams"].([]M)
	if len(streams) != 2 || streams[0]["direction"] != "RX" || streams[1]["direction"] != "TX" {
		t.Fatalf("TX/RX streams were merged: %#v", streams)
	}
	flow := streams[1]["flowControl"].([]M)
	if len(flow) != 1 || flow[0]["status"] != "continue-to-send" || result["incompleteCount"] != 1 {
		t.Fatalf("flow control or incomplete payload not shown: %#v", result)
	}
}

func TestOfflineISOTPHandlesEscapeLengthAndRejectsInvalidInput(t *testing.T) {
	result, err := parseOfflineISOTPTrace([]offlineISOTPFrame{{CANID: "7E8", Direction: "RX", Data: "00 09 62 F1 81 01 02 03 04 05 06"}})
	if err != nil {
		t.Fatal(err)
	}
	message := result["streams"].([]M)[0]["messages"].([]M)[0]
	if message["length"] != 9 || message["status"] != "complete" {
		t.Fatalf("escape-length single frame not decoded: %#v", message)
	}
	for _, frame := range []offlineISOTPFrame{
		{CANID: "xyz", Direction: "RX", Data: "01"},
		{CANID: "7E8", Direction: "BOTH", Data: "01"},
		{CANID: "7E8", Direction: "RX", Data: "1"},
	} {
		if _, err := parseOfflineISOTPTrace([]offlineISOTPFrame{frame}); err == nil {
			t.Fatalf("accepted malformed frame: %+v", frame)
		}
	}
	partial, err := parseOfflineISOTPTrace([]offlineISOTPFrame{{CANID: "7E8", Direction: "RX", Data: "10"}})
	if err != nil || len(partial["frameErrors"].([]M)) != 1 {
		t.Fatalf("truncated frame must be reported in the analysis: %#v %v", partial, err)
	}
}
