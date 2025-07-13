package slack

import (
	"strings"
	"teslakit/pkg/types"
	"testing"
)

func TestNewTeslaDataHandler(t *testing.T) {
	config := &types.Config{
		Alerts: struct {
			Range struct {
				ThresholdKm int
				Increment   int
			}
			InteriorTemp struct {
				ThresholdC int
				Increment  int
			}
			TPMS struct {
				LowPressureBar float64
				DeviationBar   float64
			}
		}{
			Range: struct {
				ThresholdKm int
				Increment   int
			}{ThresholdKm: 100, Increment: 10},
			InteriorTemp: struct {
				ThresholdC int
				Increment  int
			}{ThresholdC: 35, Increment: 2},
			TPMS: struct {
				LowPressureBar float64
				DeviationBar   float64
			}{LowPressureBar: 2.75, DeviationBar: 0.2},
		},
	}

	handler := NewTeslaDataHandler(config, nil)
	if handler == nil {
		t.Error("Expected non-nil handler")
	}

	if handler.config != config {
		t.Error("Config not properly set")
	}
}

func TestFormatVehicleStatus(t *testing.T) {
	config := &types.Config{}
	handler := NewTeslaDataHandler(config, nil)

	// Test with nil data
	result := handler.FormatVehicleStatus(nil)
	if result != "❌ No vehicle data available" {
		t.Errorf("Expected no data message, got: %s", result)
	}

	// Test with sample data
	data := &VehicleData{
		BatteryLevel:   75,
		EstRange:       300.5,
		ChargeState:    "Not charging",
		InteriorTemp:   22.5,
		ExteriorTemp:   18.0,
		TirePressureFL: 2.8,
		TirePressureFR: 2.8,
		TirePressureRL: 2.7,
		TirePressureRR: 2.7,
		ShiftState:     "P",
		Speed:          0,
		Timestamp:      "2024-01-01 12:00:00",
	}

	result = handler.FormatVehicleStatus(data)
	if result == "" {
		t.Error("Expected non-empty result")
	}

	// Check for expected content
	expectedStrings := []string{
		"Tesla Vehicle Status",
		"75%",
		"300.5 km",
		"22.5°C",
		"18.0°C",
		"2.80 bar",
		"2.70 bar",
	}

	for _, expected := range expectedStrings {
		if !strings.Contains(result, expected) {
			t.Errorf("Result should contain '%s', got: %s", expected, result)
		}
	}
}

func TestFormatAlert(t *testing.T) {
	config := &types.Config{}
	handler := NewTeslaDataHandler(config, nil)

	testCases := []struct {
		alertType string
		message   string
		emoji     string
		title     string
	}{
		{"range", "Low battery alert", "🪫", "Low Battery Alert"},
		{"temperature", "High temp alert", "🔥", "Temperature Alert"},
		{"tpms", "Low pressure alert", "🛞", "Tire Pressure Alert"},
		{"unknown", "Generic alert", "⚠️", "Vehicle Alert"},
	}

	for _, tc := range testCases {
		result := handler.FormatAlert(tc.alertType, tc.message)

		if !strings.Contains(result, tc.emoji) {
			t.Errorf("Alert should contain emoji '%s' for type '%s'", tc.emoji, tc.alertType)
		}

		if !strings.Contains(result, tc.title) {
			t.Errorf("Alert should contain title '%s' for type '%s'", tc.title, tc.alertType)
		}

		if !strings.Contains(result, tc.message) {
			t.Errorf("Alert should contain message '%s'", tc.message)
		}
	}
}

func TestParseMQTTData(t *testing.T) {
	config := &types.Config{}
	handler := NewTeslaDataHandler(config, nil)

	testCases := []struct {
		topic   string
		payload string
		field   string
		value   interface{}
	}{
		{"teslamate/cars/1/battery_level", "75", "BatteryLevel", 75},
		{"teslamate/cars/1/est_battery_range", "300.5", "EstRange", 300.5},
		{"teslamate/cars/1/charging_state", "Charging", "ChargeState", "Charging"},
		{"teslamate/cars/1/inside_temp", "22.5", "InteriorTemp", 22.5},
		{"teslamate/cars/1/tpms_pressure_fl", "2.8", "TirePressureFL", 2.8},
	}

	for _, tc := range testCases {
		data := handler.ParseMQTTData(tc.topic, tc.payload)
		if data == nil {
			t.Errorf("Expected non-nil data for topic %s", tc.topic)
			continue
		}

		// Check specific field based on test case
		switch tc.field {
		case "BatteryLevel":
			if data.BatteryLevel != tc.value.(int) {
				t.Errorf("Expected BatteryLevel %d, got %d", tc.value.(int), data.BatteryLevel)
			}
		case "EstRange":
			if data.EstRange != tc.value.(float64) {
				t.Errorf("Expected EstRange %f, got %f", tc.value.(float64), data.EstRange)
			}
		case "ChargeState":
			if data.ChargeState != tc.value.(string) {
				t.Errorf("Expected ChargeState %s, got %s", tc.value.(string), data.ChargeState)
			}
		case "InteriorTemp":
			if data.InteriorTemp != tc.value.(float64) {
				t.Errorf("Expected InteriorTemp %f, got %f", tc.value.(float64), data.InteriorTemp)
			}
		case "TirePressureFL":
			if data.TirePressureFL != tc.value.(float64) {
				t.Errorf("Expected TirePressureFL %f, got %f", tc.value.(float64), data.TirePressureFL)
			}
		}
	}
}

func TestGetVehicleStatusCommand(t *testing.T) {
	config := &types.Config{
		Alerts: struct {
			Range struct {
				ThresholdKm int
				Increment   int
			}
			InteriorTemp struct {
				ThresholdC int
				Increment  int
			}
			TPMS struct {
				LowPressureBar float64
				DeviationBar   float64
			}
		}{
			Range: struct {
				ThresholdKm int
				Increment   int
			}{ThresholdKm: 100, Increment: 10},
			InteriorTemp: struct {
				ThresholdC int
				Increment  int
			}{ThresholdC: 35, Increment: 2},
			TPMS: struct {
				LowPressureBar float64
				DeviationBar   float64
			}{LowPressureBar: 2.75, DeviationBar: 0.2},
		},
	}

	handler := NewTeslaDataHandler(config, nil)
	result := handler.GetVehicleStatusCommand()

	if result == "" {
		t.Error("Expected non-empty result")
	}

	expectedStrings := []string{
		"Tesla Vehicle Status",
		"100 km",
		"35°C",
		"2.75 bar",
		"TeslaMate",
	}

	for _, expected := range expectedStrings {
		if !strings.Contains(result, expected) {
			t.Errorf("Result should contain '%s'", expected)
		}
	}
}

func TestHandleTeslaSubcommand(t *testing.T) {
	config := &types.Config{}
	handler := NewTeslaDataHandler(config, nil)

	testCases := []struct {
		subcommand string
		expected   string
	}{
		{"alerts", "Recent Tesla Alerts"},
		{"config", "Tesla Monitoring Configuration"},
		{"help", "Tesla Command Help"},
		{"", "Tesla Vehicle Status"},        // default case
		{"unknown", "Tesla Vehicle Status"}, // default case
	}

	for _, tc := range testCases {
		result := handler.HandleTeslaSubcommand(tc.subcommand)
		if !strings.Contains(result, tc.expected) {
			t.Errorf("Subcommand '%s' should contain '%s'", tc.subcommand, tc.expected)
		}
	}
}
