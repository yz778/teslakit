package main

import (
	"os"
	"testing"
)

// Test stubs for alert functions
var (
	testAlertCalled  bool
	testAlertMessage string
)

func testAlertAll(message string) {
	testAlertCalled = true
	testAlertMessage = message
}

func TestMain(m *testing.M) {
	// Set up test environment
	setupTestConfig()
	code := m.Run()
	os.Exit(code)
}

func setupTestConfig() {
	// Set default test configuration
	config.MQTT.BrokerURL = "tcp://localhost:1883"
	config.MQTT.Topic = "teslamate/cars/1/#"
	config.MQTT.Username = "test"
	config.MQTT.Password = "test"

	config.Slack.WebhookURL = "https://hooks.slack.com/test"

	config.Email.SMTPHost = "smtp.test.com"
	config.Email.SMTPPort = 587
	config.Email.SMTPUsername = "test@test.com"
	config.Email.SMTPPassword = "password"
	config.Email.From = "test@test.com"
	config.Email.To = "alerts@test.com"

	config.Alerts.Range.ThresholdKm = 100
	config.Alerts.Range.Increment = 10

	config.Alerts.InteriorTemp.ThresholdC = 35
	config.Alerts.InteriorTemp.Increment = 2

	config.Alerts.TPMS.LowPressureBar = 2.75
	config.Alerts.TPMS.DeviationBar = 0.2

	// Initialize state
	state.TPMSData = make(map[string]string)
	resetState()

	// Replace alert function with test stub
	currentAlertFunc = testAlertAll
}

func resetTestAlert() {
	testAlertCalled = false
	testAlertMessage = ""
}

func TestResetState(t *testing.T) {
	// Set some initial state
	val1 := 50.0
	val2 := 40.0
	state.LastAlerted.Range = &val1
	state.LastAlerted.InsideTemp = &val2
	state.TPMSData["test"] = "value"

	// Reset state
	resetState()

	// Verify state is reset
	if state.LastAlerted.Range != nil {
		t.Error("Expected Range to be nil after reset")
	}
	if state.LastAlerted.InsideTemp != nil {
		t.Error("Expected InsideTemp to be nil after reset")
	}
	if len(state.TPMSData) != 0 {
		t.Error("Expected TPMSData to be empty after reset")
	}
}

func TestGetEnvAsInt(t *testing.T) {
	tests := []struct {
		name         string
		envKey       string
		envValue     string
		defaultValue int
		expected     int
	}{
		{"Valid integer", "TEST_INT", "42", 10, 42},
		{"Invalid integer", "TEST_INT", "invalid", 10, 10},
		{"Empty value", "TEST_INT", "", 10, 10},
		{"Unset env var", "UNSET_VAR", "", 10, 10},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.envValue != "" {
				os.Setenv(tt.envKey, tt.envValue)
				defer os.Unsetenv(tt.envKey)
			}

			result := getEnvAsInt(tt.envKey, tt.defaultValue)
			if result != tt.expected {
				t.Errorf("Expected %d, got %d", tt.expected, result)
			}
		})
	}
}

func TestGetEnvAsFloat(t *testing.T) {
	tests := []struct {
		name         string
		envKey       string
		envValue     string
		defaultValue float64
		expected     float64
	}{
		{"Valid float", "TEST_FLOAT", "3.14", 1.0, 3.14},
		{"Invalid float", "TEST_FLOAT", "invalid", 1.0, 1.0},
		{"Empty value", "TEST_FLOAT", "", 1.0, 1.0},
		{"Unset env var", "UNSET_VAR", "", 1.0, 1.0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.envValue != "" {
				os.Setenv(tt.envKey, tt.envValue)
				defer os.Unsetenv(tt.envKey)
			}

			result := getEnvAsFloat(tt.envKey, tt.defaultValue)
			if result != tt.expected {
				t.Errorf("Expected %f, got %f", tt.expected, result)
			}
		})
	}
}

func TestHandleMqttMessage(t *testing.T) {
	// Track if handlers were called
	handlerCalled := false
	originalHandlers := HANDLERS

	// Replace handlers with test handler
	HANDLERS = []HandlerFunc{
		func(topic string, payload string) {
			handlerCalled = true
		},
	}
	defer func() { HANDLERS = originalHandlers }()

	handleMqttMessage("test/topic", "test_payload")

	if !handlerCalled {
		t.Error("Expected handler to be called")
	}
}

func TestCheckLowRange(t *testing.T) {
	topic := "teslamate/cars/1/est_battery_range_km"

	t.Run("should not alert if topic is wrong", func(t *testing.T) {
		resetState()
		resetTestAlert()
		checkLowRange("wrong/topic", "99")
		if state.LastAlerted.Range != nil {
			t.Error("Expected no state change for wrong topic")
		}
		if testAlertCalled {
			t.Error("Expected no alert for wrong topic")
		}
	})

	t.Run("should not alert if range is above threshold", func(t *testing.T) {
		resetState()
		resetTestAlert()
		checkLowRange(topic, "150")
		if state.LastAlerted.Range != nil {
			t.Error("Expected no alert for range above threshold")
		}
		if testAlertCalled {
			t.Error("Expected no alert for range above threshold")
		}
	})

	t.Run("should alert when range drops below threshold for the first time", func(t *testing.T) {
		resetState()
		resetTestAlert()
		checkLowRange(topic, "99")
		if state.LastAlerted.Range == nil || *state.LastAlerted.Range != 99.0 {
			t.Error("Expected range to be set to 99 after first alert")
		}
		if !testAlertCalled {
			t.Error("Expected alert to be called")
		}
	})

	t.Run("should not re-alert if range decreases but not by increment amount", func(t *testing.T) {
		resetState()
		resetTestAlert()
		checkLowRange(topic, "99")
		resetTestAlert() // Reset after first alert
		checkLowRange(topic, "95")
		if testAlertCalled {
			t.Error("Expected no re-alert for small decrease")
		}
	})

	t.Run("should re-alert when range drops by increment amount", func(t *testing.T) {
		resetState()
		resetTestAlert()
		checkLowRange(topic, "99")
		resetTestAlert() // Reset after first alert
		checkLowRange(topic, "89")
		if !testAlertCalled {
			t.Error("Expected re-alert when range drops by increment")
		}
	})

	t.Run("should handle invalid payload gracefully", func(t *testing.T) {
		resetState()
		resetTestAlert()
		checkLowRange(topic, "invalid")
		if state.LastAlerted.Range != nil {
			t.Error("Expected no state change for invalid payload")
		}
		if testAlertCalled {
			t.Error("Expected no alert for invalid payload")
		}
	})
}

func TestCheckInteriorTemp(t *testing.T) {
	topic := "teslamate/cars/1/inside_temp"

	t.Run("should not alert if topic is wrong", func(t *testing.T) {
		resetState()
		resetTestAlert()
		checkInteriorTemp("wrong/topic", "36")
		if state.LastAlerted.InsideTemp != nil {
			t.Error("Expected no state change for wrong topic")
		}
		if testAlertCalled {
			t.Error("Expected no alert for wrong topic")
		}
	})

	t.Run("should not alert if temperature is below threshold", func(t *testing.T) {
		resetState()
		resetTestAlert()
		checkInteriorTemp(topic, "30")
		if state.LastAlerted.InsideTemp != nil {
			t.Error("Expected no alert for temperature below threshold")
		}
		if testAlertCalled {
			t.Error("Expected no alert for temperature below threshold")
		}
	})

	t.Run("should alert when temperature rises above threshold", func(t *testing.T) {
		resetState()
		resetTestAlert()
		checkInteriorTemp(topic, "36")
		if state.LastAlerted.InsideTemp == nil || *state.LastAlerted.InsideTemp != 36.0 {
			t.Error("Expected temperature to be set to 36 after first alert")
		}
		if !testAlertCalled {
			t.Error("Expected alert to be called")
		}
	})

	t.Run("should not re-alert if temperature increases but not by increment amount", func(t *testing.T) {
		resetState()
		resetTestAlert()
		checkInteriorTemp(topic, "36")
		resetTestAlert() // Reset after first alert
		checkInteriorTemp(topic, "37")
		if testAlertCalled {
			t.Error("Expected no re-alert for small increase")
		}
	})

	t.Run("should re-alert when temperature increases by increment amount", func(t *testing.T) {
		resetState()
		resetTestAlert()
		checkInteriorTemp(topic, "36")
		resetTestAlert() // Reset after first alert
		checkInteriorTemp(topic, "38")
		if !testAlertCalled {
			t.Error("Expected re-alert when temperature increases by increment")
		}
	})

	t.Run("should handle invalid payload gracefully", func(t *testing.T) {
		resetState()
		resetTestAlert()
		checkInteriorTemp(topic, "invalid")
		if state.LastAlerted.InsideTemp != nil {
			t.Error("Expected no state change for invalid payload")
		}
		if testAlertCalled {
			t.Error("Expected no alert for invalid payload")
		}
	})
}

func TestCheckTpms(t *testing.T) {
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
		resetState()
		resetTestAlert()
		checkTpms("wrong/topic", "2.8")
		if len(state.TPMSData) != 0 {
			t.Error("Expected no state change for wrong topic")
		}
		if testAlertCalled {
			t.Error("Expected no alert for wrong topic")
		}
	})

	t.Run("should not alert if all data is not present", func(t *testing.T) {
		resetState()
		resetTestAlert()
		checkTpms("teslamate/cars/1/tpms_pressure_fl", "2.8")
		if len(state.TPMSData) != 1 {
			t.Error("Expected data to be stored")
		}
		if testAlertCalled {
			t.Error("Expected no alert when data is incomplete")
		}
	})

	t.Run("should alert for low pressure", func(t *testing.T) {
		resetState()
		resetTestAlert()
		testData := make(map[string]string)
		for k, v := range allTpmsTopics {
			testData[k] = v
		}
		testData["teslamate/cars/1/tpms_pressure_fl"] = "2.5"

		for topic, payload := range testData {
			checkTpms(topic, payload)
		}

		if !testAlertCalled {
			t.Error("Expected alert for low pressure")
		}
		if len(state.TPMSData) != 0 {
			t.Error("Expected TPMSData to be reset after alert")
		}
	})

	t.Run("should not alert for normal pressures", func(t *testing.T) {
		resetState()
		resetTestAlert()
		for topic, payload := range allTpmsTopics {
			checkTpms(topic, payload)
		}

		if testAlertCalled {
			t.Error("Expected no alert for normal pressures")
		}
		if len(state.TPMSData) == 0 {
			t.Error("Expected TPMSData to remain when no alert is triggered")
		}
	})
}
