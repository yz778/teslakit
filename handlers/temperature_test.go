package handlers

import (
	"teslakit/pkg/types"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTemperatureHandler(t *testing.T) {
	// Setup test config
	config := &types.Config{}
	config.MQTT.Topic = "teslamate/cars/1"
	config.Alerts.InteriorTemp.ThresholdC = 35
	config.Alerts.InteriorTemp.Increment = 2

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

	handler := NewTemperatureHandler(deps)
	topic := "teslamate/cars/1/inside_temp"

	t.Run("should not alert if topic is wrong", func(t *testing.T) {
		alertCalled = false

		handler.lastAlerted = nil
		handler.Handle("wrong/topic", "36")
		assert.Nil(t, handler.lastAlerted, "Expected no state change for wrong topic")
		assert.False(t, alertCalled, "Expected no alert for wrong topic")
	})

	t.Run("should not alert if temperature is below threshold", func(t *testing.T) {
		alertCalled = false

		handler.lastAlerted = nil
		handler.Handle(topic, "30")
		assert.Nil(t, handler.lastAlerted, "Expected no alert for temperature below threshold")
		assert.False(t, alertCalled, "Expected no alert for temperature below threshold")
	})

	t.Run("should alert when temperature rises above threshold", func(t *testing.T) {
		alertCalled = false

		handler.lastAlerted = nil
		handler.Handle(topic, "36")
		assert.NotNil(t, handler.lastAlerted, "Expected temperature to be set after first alert")
		assert.Equal(t, 36.0, *handler.lastAlerted, "Expected temperature to be set to 36 after first alert")
		assert.True(t, alertCalled, "Expected alert to be called")
	})

	t.Run("should not re-alert if temperature increases but not by increment amount", func(t *testing.T) {
		alertCalled = false

		handler.lastAlerted = nil
		handler.Handle(topic, "36")
		alertCalled = false // Reset after first alert
		handler.Handle(topic, "37")
		assert.False(t, alertCalled, "Expected no re-alert for small increase")
	})

	t.Run("should re-alert when temperature increases by increment amount", func(t *testing.T) {
		alertCalled = false

		handler.lastAlerted = nil
		handler.Handle(topic, "36")
		alertCalled = false // Reset after first alert
		handler.Handle(topic, "38")
		assert.True(t, alertCalled, "Expected re-alert when temperature increases by increment")
	})

	t.Run("should handle invalid payload gracefully", func(t *testing.T) {
		alertCalled = false

		handler.lastAlerted = nil
		handler.Handle(topic, "invalid")
		assert.Nil(t, handler.lastAlerted, "Expected no state change for invalid payload")
		assert.False(t, alertCalled, "Expected no alert for invalid payload")
	})
}
