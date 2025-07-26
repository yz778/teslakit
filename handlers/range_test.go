package handlers

import (
	"teslakit/pkg/types"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRangeHandler(t *testing.T) {
	// Setup test config
	config := &types.Config{}
	config.MQTT.Topic = "teslamate/cars/1"
	config.Alerts.Range.ThresholdKm = 100
	config.Alerts.Range.Increment = 10

	// Test alert function
	var alertCalled bool
	testAlertFunc := func(message string) {
		alertCalled = true
	}

	vehicleDataStore := types.NewVehicleDataStore()
	deps := &SharedDependencies{
		Config:           config,
		AlertFunc:        testAlertFunc,
		VehicleDataStore: vehicleDataStore,
	}

	handler := NewRangeHandler(deps)
	topic := "teslamate/cars/1/est_battery_range_km"

	t.Run("should not alert if topic is wrong", func(t *testing.T) {
		alertCalled = false
		handler.Handle("wrong/topic", "99")
		assert.Nil(t, handler.lastAlerted, "Expected no state change for wrong topic")
		assert.False(t, alertCalled, "Expected no alert for wrong topic")
	})

	t.Run("should not alert if range is above threshold", func(t *testing.T) {
		alertCalled = false
		handler.lastAlerted = nil
		handler.Handle(topic, "150")
		assert.Nil(t, handler.lastAlerted, "Expected no alert for range above threshold")
		assert.False(t, alertCalled, "Expected no alert for range above threshold")
	})

	t.Run("should alert when range drops below threshold for the first time", func(t *testing.T) {
		alertCalled = false
		handler.lastAlerted = nil
		handler.Handle(topic, "99")
		assert.NotNil(t, handler.lastAlerted, "Expected range to be set after first alert")
		assert.Equal(t, 99.0, *handler.lastAlerted, "Expected range to be set to 99 after first alert")
		assert.True(t, alertCalled, "Expected alert to be called")
	})

	t.Run("should not re-alert if range decreases but not by increment amount", func(t *testing.T) {
		alertCalled = false
		handler.lastAlerted = nil
		handler.Handle(topic, "99")
		alertCalled = false // Reset after first alert
		handler.Handle(topic, "95")
		assert.False(t, alertCalled, "Expected no re-alert for small decrease")
	})

	t.Run("should re-alert when range drops by increment amount", func(t *testing.T) {
		alertCalled = false
		handler.lastAlerted = nil
		handler.Handle(topic, "99")
		alertCalled = false // Reset after first alert
		handler.Handle(topic, "89")
		assert.True(t, alertCalled, "Expected re-alert when range drops by increment")
	})

	t.Run("should handle invalid payload gracefully", func(t *testing.T) {
		alertCalled = false
		handler.lastAlerted = nil
		handler.Handle(topic, "invalid")
		assert.Nil(t, handler.lastAlerted, "Expected no state change for invalid payload")
		assert.False(t, alertCalled, "Expected no alert for invalid payload")
	})
}
