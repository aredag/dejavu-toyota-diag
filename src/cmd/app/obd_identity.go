package main

import (
	"encoding/json"
	"path/filepath"
	"time"

	"mytoyota/internal/obdidentity"
)

const obdIdentityFile = "obd-identity.json"

func obdIdentityPath(root string) string {
	return filepath.Join(root, "data", "identification", obdIdentityFile)
}

// storeOBDIdentity keeps a valid full VIN only in the private local identity file.
// Its return value is safe for ordinary API responses, logs, and session events.
func storeOBDIdentity(root string, event M) (M, error) {
	vin := str(event["vin"])
	vinStatus := str(event["vinStatus"])
	if vin != "" {
		if err := obdidentity.ValidateVIN(vin); err != nil {
			vin = ""
			vinStatus = "invalid_response"
		}
	}
	if vinStatus == "received" && vin == "" {
		vinStatus = "invalid_response"
	}

	saved := M{
		"capturedAt":        time.Now().UTC().Format(time.RFC3339),
		"source":            "Local OBD-II Mode 09 response",
		"status":            str(event["status"]),
		"responseCAN":       str(event["responseCAN"]),
		"supportedPIDs":     event["supportedPIDs"],
		"vin":               vin,
		"vinStatus":         vinStatus,
		"calibrationStatus": str(event["calibrationStatus"]),
		"calibrationIDs":    event["calibrationIDs"],
		"cvnStatus":         str(event["cvnStatus"]),
		"cvns":              event["cvns"],
	}
	public := publicOBDIdentity(saved)
	data, err := json.MarshalIndent(saved, "", "  ")
	if err != nil {
		return public, err
	}
	if _, err = saveImport(filepath.Dir(obdIdentityPath(root)), obdIdentityFile, data); err != nil {
		return public, err
	}
	return public, nil
}

func publicOBDIdentity(saved M) M {
	vin := str(saved["vin"])
	masked := ""
	if vin != "" {
		masked = obdidentity.MaskVIN(vin)
	}
	return M{
		"available":         true,
		"capturedAt":        saved["capturedAt"],
		"source":            saved["source"],
		"status":            saved["status"],
		"vehicleStatus":     "candidate_not_decoded",
		"responseCAN":       saved["responseCAN"],
		"supportedPIDs":     saved["supportedPIDs"],
		"vinMasked":         masked,
		"vinStatus":         saved["vinStatus"],
		"storageStatus":     "saved_locally",
		"calibrationStatus": saved["calibrationStatus"],
		"calibrationIDs":    saved["calibrationIDs"],
		"cvnStatus":         saved["cvnStatus"],
		"cvns":              saved["cvns"],
	}
}

func loadPublicOBDIdentity(root string) M {
	saved := obj(loadJSON(obdIdentityPath(root)))
	if len(saved) == 0 {
		return M{"available": false, "status": "not_run"}
	}
	return publicOBDIdentity(saved)
}
