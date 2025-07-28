package handlers

import (
	"teslakit/pkg/types"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTPMSHandler(t *testing.T) {
	// Setup test config
	config := &types.Config{}
	config.MQTT.Topic = "teslamate/cars/1"
	config.Alerts.TPMS.LowPressureBar = 2.75
	config.Alerts.TPMS.DeviationBar = 0.2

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
		alertCalled = false
		handler := NewTPMSHandler(deps)
		handler.Handle("wrong/topic", "2.8")
		assert.Equal(t, 0.0, handler.data.PressureFL, "Expected no state change for wrong topic")
		assert.False(t, alertCalled, "Expected no alert for wrong topic")
	})

	t.Run("should not alert if all data is not present", func(t *testing.T) {
		alertCalled = false
		handler := NewTPMSHandler(deps)
		handler.Handle("teslamate/cars/1/tpms_pressure_fl", "2.8")
		assert.Equal(t, 2.8, handler.data.PressureFL, "Expected data to be stored")
		assert.False(t, alertCalled, "Expected no alert when data is incomplete")
	})

	t.Run("should alert for low pressure and maintain state", func(t *testing.T) {
		alertCalled = false
		handler := NewTPMSHandler(deps)
		testData := make(map[string]string)
		for k, v := range allTpmsTopics {
			testData[k] = v
		}
		testData["teslamate/cars/1/tpms_pressure_fl"] = "2.5" // Set low pressure

		for topic, payload := range testData {
			handler.Handle(topic, payload)
		}

		assert.True(t, alertCalled, "Expected alert for low pressure")
		assert.True(t, handler.lastAlerted, "Expected lastAlerted to be true after alert")
		assert.Equal(t, 2.5, handler.data.PressureFL, "Expected TPMSData to NOT be reset after alert") // Data should persist
	})

	t.Run("should not alert for normal pressures", func(t *testing.T) {
		alertCalled = false
		handler := NewTPMSHandler(deps)
		
		// Set up all normal pressure data
		for topic, payload := range allTpmsTopics {
			handler.Handle(topic, payload)
		}

		assert.False(t, alertCalled, "Expected no alert for normal pressures")
		assert.Equal(t, 2.8, handler.data.PressureFL, "Expected TPMSData to remain when no alert is triggered")
	})

	t.Run("should alert for soft warning", func(t *testing.T) {
		alertCalled = false
		handler := NewTPMSHandler(deps)
		testData := make(map[string]string)
		for k, v := range allTpmsTopics {
			testData[k] = v
		}
		testData["teslamate/cars/1/tpms_soft_warning_fl"] = "true"

		for topic, payload := range testData {
			handler.Handle(topic, payload)
		}

		assert.True(t, alertCalled, "Expected alert for soft warning")
		assert.True(t, handler.lastAlerted, "Expected lastAlerted to be true after alert")
		assert.NotEqual(t, 0.0, handler.data.PressureFL, "Expected TPMSData to NOT be reset after alert")
	})

	t.Run("should not alert for normal pressures and no soft warnings", func(t *testing.T) {
		alertCalled = false
		handler := NewTPMSHandler(deps)
		
		// Set up all normal data
		for topic, payload := range allTpmsTopics {
			handler.Handle(topic, payload)
		}

		assert.False(t, alertCalled, "Expected no alert for normal pressures and no soft warnings")
		assert.Equal(t, 2.8, handler.data.PressureFL, "Expected TPMSData to remain when no alert is triggered")
	})

	t.Run("should reset state when alert condition clears", func(t *testing.T) {
		handler := NewTPMSHandler(deps)

		// First, trigger an alert condition
		alertCalled = false
		initialTestData := make(map[string]string)
		for k, v := range allTpmsTopics {
			initialTestData[k] = v
		}
		initialTestData["teslamate/cars/1/tpms_pressure_fl"] = "2.5"
		for topic, payload := range initialTestData {
			handler.Handle(topic, payload)
		}
		// At this point, lastAlerted should be true and data should be populated
		assert.True(t, alertCalled, "Expected alert to be called for low pressure")
		assert.True(t, handler.lastAlerted, "Expected lastAlerted to be true after initial alert")
		assert.Equal(t, 2.5, handler.data.PressureFL, "Expected data to be present after initial alert")

		// Now, simulate the condition clearing
		alertCalled = false // Reset alert flag to check if new alert is called
		clearedTestData := make(map[string]string)
		for k, v := range allTpmsTopics {
			clearedTestData[k] = v
		}
		clearedTestData["teslamate/cars/1/tpms_pressure_fl"] = "2.8" // Pressure back to normal

		for topic, payload := range clearedTestData {
			handler.Handle(topic, payload)
		}

		assert.False(t, alertCalled, "Expected no new alert when condition clears")
		assert.False(t, handler.lastAlerted, "Expected lastAlerted to be false after condition clears")
		assert.Equal(t, 0.0, handler.data.PressureFL, "Expected TPMSData to be reset after condition clears")
	})
}
