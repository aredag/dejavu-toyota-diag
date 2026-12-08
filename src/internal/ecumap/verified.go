package ecumap

import (
	_ "embed"
	"encoding/json"
	"strconv"
	"strings"
)

type Route struct {
	ID           int      `json:"id"`
	Name         string   `json:"name"`
	RequestCAN   string   `json:"requestCan"`
	ResponseCAN  string   `json:"responseCan"`
	TxExt        *byte    `json:"txExt"`
	RxExt        *byte    `json:"rxExt"`
	Calibrations []string `json:"calibrations"`
	TxRow        int      `json:"txRow"`
	RxRow        int      `json:"rxRow"`
}

const Source = "20261205184238578.gtsr / com_20261205184042876.log"

//go:embed verified.json
var raw []byte

func Routes() []Route {
	var list []Route
	if err := json.Unmarshal(raw, &list); err != nil {
		return nil
	}
	return list
}

func ForMode(mode string) (Route, bool) {
	idText, ok := strings.CutPrefix(mode, "ecu:")
	if !ok {
		return Route{}, false
	}
	id, err := strconv.Atoi(idText)
	if err != nil {
		return Route{}, false
	}
	for _, route := range Routes() {
		if route.ID == id {
			return route, true
		}
	}
	return Route{}, false
}
