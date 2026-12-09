package main

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
)

const vehicleProfileLimit = 8192

type vehicleProfileInput struct {
	Manufacturer string `json:"manufacturer"`
	Model        string `json:"model"`
	ModelYear    int    `json:"modelYear"`
	ModelFamily  string `json:"modelFamily"`
	Engine       string `json:"engine"`
	Market       string `json:"market"`
}

func saveVehicleProfile(root string, input vehicleProfileInput) (M, error) {
	manufacturer, err := profileText("manufacturer", input.Manufacturer, 80, true)
	if err != nil {
		return nil, err
	}
	model, err := profileText("model", input.Model, 120, true)
	if err != nil {
		return nil, err
	}
	modelFamily, err := profileText("modelFamily", input.ModelFamily, 80, false)
	if err != nil {
		return nil, err
	}
	engine, err := profileText("engine", input.Engine, 80, false)
	if err != nil {
		return nil, err
	}
	market, err := profileText("market", input.Market, 80, false)
	if err != nil {
		return nil, err
	}
	if input.ModelYear != 0 && (input.ModelYear < 1886 || input.ModelYear > 2100) {
		return nil, fmt.Errorf("modelYear must be empty or between 1886 and 2100")
	}

	path := filepath.Join(root, "data", "catalog", "vehicle-profile.json")
	current := obj(loadJSON(path))
	profile := M{}
	for key, value := range current {
		profile[key] = value
	}
	profile["manufacturer"] = manufacturer
	profile["model"] = model
	profile["modelYear"] = input.ModelYear
	profile["modelFamily"] = modelFamily
	profile["engine"] = engine
	profile["market"] = market
	// VIN, adapter flags, and unrecognized local metadata stay untouched.
	data, err := json.MarshalIndent(profile, "", "  ")
	if err != nil {
		return nil, err
	}
	if _, err := saveImport(filepath.Dir(path), filepath.Base(path), data); err != nil {
		return nil, err
	}
	return profile, nil
}

func profileText(field, value string, max int, required bool) (string, error) {
	for _, r := range value {
		if r < 0x20 || r == 0x7f {
			return "", fmt.Errorf("%s contains a control character", field)
		}
	}
	value = strings.TrimSpace(value)
	if len([]rune(value)) > max {
		return "", fmt.Errorf("%s exceeds %d characters", field, max)
	}
	if required && value == "" {
		return "", fmt.Errorf("%s is required", field)
	}
	return value, nil
}

func validateVehicleProfileRequest(input vehicleProfileInput) error {
	_, err := profileText("manufacturer", input.Manufacturer, 80, true)
	if err != nil {
		return err
	}
	_, err = profileText("model", input.Model, 120, true)
	if err != nil {
		return err
	}
	for _, field := range []struct {
		name  string
		value string
		max   int
	}{{"modelFamily", input.ModelFamily, 80}, {"engine", input.Engine, 80}, {"market", input.Market, 80}} {
		if _, err := profileText(field.name, field.value, field.max, false); err != nil {
			return err
		}
	}
	if input.ModelYear != 0 && (input.ModelYear < 1886 || input.ModelYear > 2100) {
		return fmt.Errorf("modelYear must be empty or between 1886 and 2100")
	}
	return nil
}
