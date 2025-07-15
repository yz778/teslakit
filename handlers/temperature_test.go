package handlers

import (
	"teslakit/pkg/types"
	"testing"
)

func TestTemperatureHandler(t *testing.T) {
	// Setup test config
	config := &types.Config{}
	config.MQTT.Topic = "teslamate/cars/1"
	config.Alerts.InteriorTemp.ThresholdC = 35
	config.Alerts.InteriorTemp.Increment = 2

	// Test alert function
	var wasAlertCalled bool
	alertFunc := func(message string) {
		wasAlertCalled = true
	}

	vehicleDataStore := types.NewVehicleDataStore()
	deps := &SharedDependencies{
		Config:           config,
		AlertFunc:        alertFunc,
		VehicleDataStore: vehicleDataStore,
	}

	handler := NewTemperatureHandler(deps)
	topic := "teslamate/cars/1/inside_temp"

	t.Run("should not alert if topic is wrong", func(t *testing.T) {
		wasAlertCalled = false

		handler.lastAlerted = nil
		handler.Handle("wrong/topic", "36")
		if handler.lastAlerted != nil {
			t.Error("Expected no state change for wrong topic")
		}
		if wasAlertCalled {
			t.Error("Expected no alert for wrong topic")
		}
	})

	t.Run("should not alert if temperature is below threshold", func(t *testing.T) {
		wasAlertCalled = false

		handler.lastAlerted = nil
		handler.Handle(topic, "30")
		if handler.lastAlerted != nil {
			t.Error("Expected no alert for temperature below threshold")
		}
		if wasAlertCalled {
			t.Error("Expected no alert for temperature below threshold")
		}
	})

	t.Run("should alert when temperature rises above threshold", func(t *testing.T) {
		wasAlertCalled = false

		handler.lastAlerted = nil
		handler.Handle(topic, "36")
		if handler.lastAlerted == nil || *handler.lastAlerted != 36.0 {
			t.Error("Expected temperature to be set to 36 after first alert")
		}
		if !wasAlertCalled {
			t.Error("Expected alert to be called")
		}
	})

	t.Run("should not re-alert if temperature increases but not by increment amount", func(t *testing.T) {
		wasAlertCalled = false

		handler.lastAlerted = nil
		handler.Handle(topic, "36")
		wasAlertCalled = false // Reset after first alert
		handler.Handle(topic, "37")
		if wasAlertCalled {
			t.Error("Expected no re-alert for small increase")
		}
	})

	t.Run("should re-alert when temperature increases by increment amount", func(t *testing.T) {
		wasAlertCalled = false

		handler.lastAlerted = nil
		handler.Handle(topic, "36")
		wasAlertCalled = false // Reset after first alert
		handler.Handle(topic, "38")
		if !wasAlertCalled {
			t.Error("Expected re-alert when temperature increases by increment")
		}
	})

	t.Run("should handle invalid payload gracefully", func(t *testing.T) {
		wasAlertCalled = false

		handler.lastAlerted = nil
		handler.Handle(topic, "invalid")
		if handler.lastAlerted != nil {
			t.Error("Expected no state change for invalid payload")
		}
		if wasAlertCalled {
			t.Error("Expected no alert for invalid payload")
		}
	})
}
