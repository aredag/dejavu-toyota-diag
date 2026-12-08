package ecumap

import (
	"strconv"
	"strings"
)

type Candidate struct {
	Route
	Order   int    `json:"order"`
	Service string `json:"service"`
}

func Candidates(id int) []Candidate {
	for _, route := range Routes() {
		if route.ID == id {
			return []Candidate{{Route: route, Order: 1, Service: "F181"}}
		}
	}
	ext := func(n byte) *byte { return &n }
	route := func(name, tx, rx string, extra *byte, order int, service string) Candidate {
		return Candidate{Route: Route{ID: id, Name: name, RequestCAN: tx, ResponseCAN: rx, TxExt: extra, RxExt: extra}, Order: order, Service: service}
	}
	switch id {
	case 148:
		return []Candidate{route("Master Switch", "750", "758", ext(0xec), 1, "21E2")}
	case 496:
		return []Candidate{route("Navigation System", "7D0", "7D8", nil, 1, "")}
	case 470:
		return []Candidate{route("Circumference Monitoring Camera Control Module", "750", "758", ext(0x7b), 1, "")}
	case 489:
		return []Candidate{
			route("Back Door", "750", "758", ext(0xb8), 1, ""),
			route("Back Door", "750", "758", ext(0x1c), 2, ""),
			route("Back Door", "727", "72F", nil, 3, ""),
		}
	default:
		return nil
	}
}

func CandidatePlan(mode string) []Candidate {
	text, ok := strings.CutPrefix(mode, "ecu-check:")
	if !ok {
		return nil
	}
	id, err := strconv.Atoi(text)
	if err != nil {
		return nil
	}
	return Candidates(id)
}

// ExecuteCandidates uses catalog order. Only an identity match ends the plan early.
func ExecuteCandidates(plan []Candidate, visit func(Candidate) (bool, error)) error {
	for _, candidate := range plan {
		confirmed, err := visit(candidate)
		if confirmed || err != nil {
			return err
		}
	}
	return nil
}
