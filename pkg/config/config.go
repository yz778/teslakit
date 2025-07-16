package config

import (
	"fmt"
	"os"
	"teslakit/pkg/types"

	"gopkg.in/yaml.v2"
)

// LoadGeofences loads geofences from a YAML file.
func LoadGeofences(filename string) ([]types.Geofence, error) {
	file, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read geofence file: %w", err)
	}
	var geofences []types.Geofence
	err = yaml.Unmarshal(file, &geofences)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal geofence file: %w", err)
	}
	return geofences, nil
}
