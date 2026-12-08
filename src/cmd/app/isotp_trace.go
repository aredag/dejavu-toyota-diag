package main

import (
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
)

const maxOfflineTraceFrames = 4096
const maxOfflineISOTPMessage = 65535

type offlineISOTPFrame struct {
	CANID     string `json:"canId"`
	Direction string `json:"direction"`
	Data      string `json:"data"`
}

type offlineISOTPStream struct {
	CANID       string
	Direction   string
	Messages    []M
	FlowControl []M
	Notes       []string
	pending     []byte
	want        int
	sequence    byte
	frameTimes  []int
}

func parseTraceCANID(value string) (uint32, error) {
	value = strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(value, "0x"), "0X"))
	if value == "" {
		return 0, fmt.Errorf("CAN ID пуст")
	}
	id, err := strconv.ParseUint(value, 16, 29)
	if err != nil {
		return 0, fmt.Errorf("некорректный CAN ID %q", value)
	}
	return uint32(id), nil
}

func parseTraceFrameData(value string) ([]byte, error) {
	compact := strings.NewReplacer(" ", "", "\t", "", "\r", "", "\n", "", "0x", "", "0X", "").Replace(value)
	if compact == "" || len(compact)%2 != 0 {
		return nil, fmt.Errorf("HEX кадра должен содержать целое число байтов")
	}
	data, err := hex.DecodeString(compact)
	if err != nil || len(data) > 64 {
		return nil, fmt.Errorf("некорректные данные CAN кадра (допустимо до 64 байт)")
	}
	return data, nil
}

func parseOfflineISOTPTrace(frames []offlineISOTPFrame) (M, error) {
	if len(frames) == 0 || len(frames) > maxOfflineTraceFrames {
		return nil, fmt.Errorf("укажите от 1 до %d CAN кадров", maxOfflineTraceFrames)
	}
	streams := make([]*offlineISOTPStream, 0, 8)
	byKey := make(map[string]*offlineISOTPStream)
	frameErrors := make([]M, 0)
	for index, frame := range frames {
		id, err := parseTraceCANID(frame.CANID)
		if err != nil {
			return nil, fmt.Errorf("кадр %d: %w", index+1, err)
		}
		direction := strings.ToUpper(strings.TrimSpace(frame.Direction))
		if direction != "RX" && direction != "TX" {
			return nil, fmt.Errorf("кадр %d: направление должно быть RX или TX", index+1)
		}
		data, err := parseTraceFrameData(frame.Data)
		if err != nil {
			return nil, fmt.Errorf("кадр %d: %w", index+1, err)
		}
		canID := fmt.Sprintf("0x%X", id)
		key := fmt.Sprintf("%X/%s", id, direction)
		stream := byKey[key]
		if stream == nil {
			stream = &offlineISOTPStream{CANID: canID, Direction: direction}
			byKey[key] = stream
			streams = append(streams, stream)
		}
		if len(data) == 0 {
			frameErrors = append(frameErrors, M{"frame": index + 1, "canId": canID, "direction": direction, "error": "пустой кадр"})
			continue
		}
		stream.frameTimes = append(stream.frameTimes, index+1)
		switch data[0] >> 4 {
		case 0:
			header := 1
			length := int(data[0] & 0x0f)
			if length == 0 {
				if len(data) < 2 {
					frameErrors = append(frameErrors, frameError(index, canID, direction, "short-frame", "обрезан escape length byte"))
					continue
				}
				header = 2
				length = int(data[1])
			}
			if length == 0 || length > 62 || len(data) < header+length {
				frameErrors = append(frameErrors, frameError(index, canID, direction, "invalid-length", "длина ISO-TP Single Frame не совпадает с кадром"))
				continue
			}
			interruptPending(stream, "interrupted-by-single-frame")
			stream.Messages = append(stream.Messages, isotpMessage("complete", data[header:header+length], []int{index + 1}, "single-frame", ""))
		case 1:
			header := 2
			if len(data) < 2 || (data[0]&0x0f != 0 && len(data) < 8) {
				frameErrors = append(frameErrors, frameError(index, canID, direction, "short-frame", "обрезан First Frame length"))
				continue
			}
			length := int(data[0]&0x0f)<<8 | int(data[1])
			if length == 0 {
				if len(data) < 6 {
					frameErrors = append(frameErrors, frameError(index, canID, direction, "short-frame", "обрезан 32-bit First Frame length"))
					continue
				}
				header = 6
				length64 := uint64(data[2])<<24 | uint64(data[3])<<16 | uint64(data[4])<<8 | uint64(data[5])
				if length64 > maxOfflineISOTPMessage {
					frameErrors = append(frameErrors, frameError(index, canID, direction, "message-too-large", "сообщение превышает лимит офлайн-анализатора"))
					continue
				}
				length = int(length64)
			}
			if length <= len(data)-header || length > maxOfflineISOTPMessage {
				frameErrors = append(frameErrors, frameError(index, canID, direction, "invalid-length", "First Frame должен содержать начало многокадрового сообщения"))
				continue
			}
			interruptPending(stream, "restarted-before-complete")
			stream.want = length
			stream.pending = append(stream.pending[:0], data[header:]...)
			stream.sequence = 1
			stream.frameTimes = []int{index + 1}
		case 2:
			if stream.want == 0 {
				stream.Notes = append(stream.Notes, fmt.Sprintf("Кадр %d: Consecutive Frame без активного First Frame", index+1))
				continue
			}
			sequence := data[0] & 0x0f
			if sequence != stream.sequence {
				message := isotpMessage("incomplete", stream.pending, stream.frameTimes, "sequence-mismatch", fmt.Sprintf("ожидался sequence %X, получен %X", stream.sequence, sequence))
				stream.Messages = append(stream.Messages, message)
				stream.pending, stream.want = nil, 0
				stream.Notes = append(stream.Notes, fmt.Sprintf("Кадр %d: сборка остановлена из-за номера последовательности", index+1))
				continue
			}
			stream.pending = append(stream.pending, data[1:]...)
			stream.frameTimes = append(stream.frameTimes, index+1)
			stream.sequence = (stream.sequence + 1) & 0x0f
			if len(stream.pending) >= stream.want {
				stream.Messages = append(stream.Messages, isotpMessage("complete", stream.pending[:stream.want], stream.frameTimes, "multi-frame", ""))
				stream.pending, stream.want = nil, 0
				stream.frameTimes = nil
			}
		case 3:
			if len(data) < 3 {
				frameErrors = append(frameErrors, frameError(index, canID, direction, "short-flow-control", "Flow Control должен содержать три байта"))
				continue
			}
			status := "continue-to-send"
			switch data[0] & 0x0f {
			case 1:
				status = "wait"
			case 2:
				status = "overflow-abort"
			case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
				status = "reserved-status"
			}
			stream.FlowControl = append(stream.FlowControl, M{"frame": index + 1, "status": status, "blockSize": data[1], "stMin": fmt.Sprintf("0x%02X", data[2])})
		default:
			frameErrors = append(frameErrors, frameError(index, canID, direction, "unknown-pci", "неизвестный тип ISO-TP PCI"))
		}
	}
	resultStreams := make([]M, 0, len(streams))
	incomplete := 0
	for _, stream := range streams {
		if stream.want > 0 {
			stream.Messages = append(stream.Messages, isotpMessage("incomplete", stream.pending, stream.frameTimes, "trace-ended", fmt.Sprintf("получено %d из %d байт; трасса завершилась до полной сборки", len(stream.pending), stream.want)))
		}
		for _, msg := range stream.Messages {
			if msg["status"] == "incomplete" {
				incomplete++
			}
		}
		resultStreams = append(resultStreams, M{"canId": stream.CANID, "direction": stream.Direction, "messages": stream.Messages, "flowControl": stream.FlowControl, "notes": stream.Notes})
	}
	return M{"mode": "OFFLINE_ISOTP_REASSEMBLY", "frameCount": len(frames), "streamCount": len(streams), "messageCount": totalISOTPmessages(streams), "incompleteCount": incomplete, "streams": resultStreams, "frameErrors": frameErrors, "txPerformed": false}, nil
}

func frameError(index int, canID, direction, code, detail string) M {
	return M{"frame": index + 1, "canId": canID, "direction": direction, "code": code, "error": detail}
}

func interruptPending(stream *offlineISOTPStream, reason string) {
	if stream.want == 0 {
		return
	}
	stream.Messages = append(stream.Messages, isotpMessage("incomplete", stream.pending, stream.frameTimes, reason, "новое сообщение началось до завершения предыдущего"))
	stream.pending, stream.want = nil, 0
	stream.frameTimes = nil
}

func isotpMessage(status string, payload []byte, frameNumbers []int, reason, detail string) M {
	frames := append([]int(nil), frameNumbers...)
	result := M{"status": status, "transport": "ISO-TP", "payload": strings.ToUpper(hex.EncodeToString(payload)), "length": len(payload), "frames": frames}
	if status == "complete" {
		result["uds"] = decodeDiagnosticPayload(payload)
	}
	if reason != "" {
		result["reason"] = reason
	}
	if detail != "" {
		result["detail"] = detail
	}
	return result
}

func totalISOTPmessages(streams []*offlineISOTPStream) int {
	total := 0
	for _, stream := range streams {
		total += len(stream.Messages)
	}
	return total
}
