package handlers

import (
	"teslakit/pkg/types"
	"testing"
)

func TestRangeHandler(t *testing.T) {
	// Setup test config
	config := &types.Config{}
	config.MQTT.Topic = "teslamate/cars/1"
	config.Alerts.Range.ThresholdKm = 100
	config.Alerts.Range.Increment = 10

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

	handler := NewRangeHandler(deps)
	topic := "teslamate/cars/1/est_battery_range_km"

	t.Run("should not alert if topic is wrong", func(t *testing.T) {
		wasAlertCalled = false
		handler.Handle("wrong/topic", "99")
		if handler.lastAlerted != nil {
			t.Error("Expected no state change for wrong topic")
		}
		if wasAlertCalled {
			t.Error("Expected no alert for wrong topic")
		}
	})

	t.Run("should not alert if range is above threshold", func(t *testing.T) {
		wasAlertCalled = false
		handler.lastAlerted = nil
		handler.Handle(topic, "150")
		if handler.lastAlerted != nil {
			t.Error("Expected no alert for range above threshold")
		}
		if wasAlertCalled {
			t.Error("Expected no alert for range above threshold")
		}
	})

	t.Run("should alert when range drops below threshold for the first time", func(t *testing.T) {
		wasAlertCalled = false
		handler.lastAlerted = nil
		handler.Handle(topic, "99")
		if handler.lastAlerted == nil || *handler.lastAlerted != 99.0 {
			t.Error("Expected range to be set to 99 after first alert")
		}
		if !wasAlertCalled {
			t.Error("Expected alert to be called")
		}
	})

	t.Run("should not re-alert if range decreases but not by increment amount", func(t *testing.T) {
		wasAlertCalled = false
		handler.lastAlerted = nil
		handler.Handle(topic, "99")
		wasAlertCalled = false // Reset after first alert
		handler.Handle(topic, "95")
		if wasAlertCalled {
			t.Error("Expected no re-alert for small decrease")
		}
	})

	t.Run("should re-alert when range drops by increment amount", func(t *testing.T) {
		wasAlertCalled = false
		handler.lastAlerted = nil
		handler.Handle(topic, "99")
		wasAlertCalled = false // Reset after first alert
		handler.Handle(topic, "89")
		if !wasAlertCalled {
			t.Error("Expected re-alert when range drops by increment")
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
