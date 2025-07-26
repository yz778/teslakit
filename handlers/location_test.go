package handlers

import (
	"testing"

	"github.com/stretchr/testify/assert"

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

	config, mockAlert := setup()

	deps := &SharedDependencies{
		Config:    config,
		AlertFunc: mockAlert.alert,
	}

	handler := NewLocationHandler(deps, geofences)

	// Car enters geofence
	handler.Handle("teslamate/cars/1/latitude", "37.7749")
	handler.Handle("teslamate/cars/1/longitude", "-122.4194")

	expectedMessage := "🚗 Entered Home"
	assert.Equal(t, expectedMessage, mockAlert.getMessage())

	// Car exits geofence
	handler.Handle("teslamate/cars/1/latitude", "37.7759")
	handler.Handle("teslamate/cars/1/longitude", "-122.4204")

	expectedMessage = "🚗 Exited Home"
	assert.Equal(t, expectedMessage, mockAlert.getMessage())
}

func TestHaversine(t *testing.T) {
	lat1, lon1 := 37.7749, -122.4194
	lat2, lon2 := 37.7759, -122.4204

	distance := haversine(lat1, lon1, lat2, lon2)
	expectedDistance := 141.74

	assert.InDelta(t, expectedDistance, distance, 0.01, "Distance should be approximately equal")
}
