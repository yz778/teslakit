package handlers

import (
	"teslakit/pkg/types"
	"testing"
)

func TestTPMSHandler(t *testing.T) {
	// Setup test config
	config := &types.Config{}
	config.MQTT.Topic = "teslamate/cars/1"
	config.Alerts.TPMS.LowPressureBar = 2.75
	config.Alerts.TPMS.DeviationBar = 0.2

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

	handler := NewTPMSHandler(deps)

	allTpmsTopics := map[string]string{
		"teslamate/cars/1/tpms_pressure_fl":     "2.8",
		"teslamate/cars/1/tpms_pressure_fr":     "2.8",
		"teslamate/cars/1/tpms_pressure_rl":     "2.8",
		"teslamate/cars/1/tpms_pressure_rr":     "2.8",
		"teslamate/cars/1/tpms_soft_warning_fl": "false",
		"teslamate/cars/1/tpms_soft_warning_fr": "false",
		"teslamate/cars/1/tpms_soft_warning_rl": "false",
		"teslamate/cars/1/tpms_soft_warning_rr": "false",
	}

	t.Run("should not alert if topic is wrong", func(t *testing.T) {
		wasAlertCalled = false
		handler.data = make(map[string]string)
		handler.Handle("wrong/topic", "2.8")
		if len(handler.data) != 0 {
			t.Error("Expected no state change for wrong topic")
		}
		if wasAlertCalled {
			t.Error("Expected no alert for wrong topic")
		}
	})

	t.Run("should not alert if all data is not present", func(t *testing.T) {
		wasAlertCalled = false
		handler.data = make(map[string]string)
		handler.Handle("teslamate/cars/1/tpms_pressure_fl", "2.8")
		if len(handler.data) != 1 {
			t.Error("Expected data to be stored")
		}
		if wasAlertCalled {
			t.Error("Expected no alert when data is incomplete")
		}
	})

	t.Run("should alert for low pressure", func(t *testing.T) {
		wasAlertCalled = false
		handler.data = make(map[string]string)
		testData := make(map[string]string)
		for k, v := range allTpmsTopics {
			testData[k] = v
		}
		testData["teslamate/cars/1/tpms_pressure_fl"] = "2.5"

		for topic, payload := range testData {
			handler.Handle(topic, payload)
		}

		if !wasAlertCalled {
			t.Error("Expected alert for low pressure")
		}
		if len(handler.data) != 0 {
			t.Error("Expected TPMSData to be reset after alert")
		}
	})

	t.Run("should not alert for normal pressures", func(t *testing.T) {
		wasAlertCalled = false
		handler.data = make(map[string]string)
		for topic, payload := range allTpmsTopics {
			handler.Handle(topic, payload)
		}

		if wasAlertCalled {
			t.Error("Expected no alert for normal pressures")
		}
		if len(handler.data) == 0 {
			t.Error("Expected TPMSData to remain when no alert is triggered")
		}
	})
}
