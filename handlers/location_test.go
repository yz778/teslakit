package handlers

import (
	"fmt"
	"sync"
	"testing"
	"teslakit/pkg/types"
)

func TestLocationHandler(t *testing.T) {
	geofences := []types.Geofence{
		{
			Name:      "Home",
			Latitude:  37.7749,
			Longitude: -122.4194,
			Radius:    100,
		},
	}

	var (
		alertMessage string
		alertMutex   sync.Mutex
	)

	alertFunc := func(message string) {
		alertMutex.Lock()
		defer alertMutex.Unlock()
		alertMessage = message
	}

	deps := &SharedDependencies{
		Config: &types.Config{
			MQTT: struct {
				BrokerURL string
				ClientID  string
				Topic     string
				Username  string
				Password  string
			}{
				Topic: "teslamate/cars/1",
			},
		},
		AlertFunc: alertFunc,
	}

	handler := NewLocationHandler(deps, geofences)

	// Car enters geofence
	handler.Handle("teslamate/cars/1/latitude", "37.7749")
	handler.Handle("teslamate/cars/1/longitude", "-122.4194")

	alertMutex.Lock()
	expectedMessage := "🚗 Entered Home"
	if alertMessage != expectedMessage {
		t.Errorf("Expected alert message '%s', but got '%s'", expectedMessage, alertMessage)
	}
	alertMutex.Unlock()

	// Car exits geofence
	handler.Handle("teslamate/cars/1/latitude", "37.7759")
	handler.Handle("teslamate/cars/1/longitude", "-122.4204")

	alertMutex.Lock()
	expectedMessage = "🚗 Exited Home"
	if alertMessage != expectedMessage {
		t.Errorf("Expected alert message '%s', but got '%s'", expectedMessage, alertMessage)
	}
	alertMutex.Unlock()
}

func TestHaversine(t *testing.T) {
	lat1, lon1 := 37.7749, -122.4194
	lat2, lon2 := 37.7759, -122.4204

	distance := haversine(lat1, lon1, lat2, lon2)
	expectedDistance := 141.74

	if fmt.Sprintf("%.2f", distance) != fmt.Sprintf("%.2f", expectedDistance) {
		t.Errorf("Expected distance %.2f, but got %.2f", expectedDistance, distance)
	}
}
