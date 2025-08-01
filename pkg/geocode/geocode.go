package geocode

import (
	"encoding/json"
	"fmt"
	"net/http"

	"teslakit/pkg/types"
)

// ReverseGeocode uses Geoapify to get a location name from lat/lon
func ReverseGeocode(appConfig *types.Config, lat, lon float64) (string, error) {
	apiKey := appConfig.Geoapify.APIKey
	if apiKey == "" {
		return "", fmt.Errorf("Geoapify API key is not set")
	}

	url := fmt.Sprintf("https://api.geoapify.com/v1/geocode/reverse?lat=%f&lon=%f&apiKey=%s", lat, lon, apiKey)

	resp, err := http.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("Geoapify API request failed with status: %s", resp.Status)
	}

	var result struct {
		Features []struct {
			Properties struct {
				Formatted string `json:"formatted"`
			} `json:"properties"`
		} `json:"features"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	if len(result.Features) > 0 {
		return result.Features[0].Properties.Formatted, nil
	}

	return "", fmt.Errorf("no location found for the given coordinates")
}
