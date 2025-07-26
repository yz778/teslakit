package slack

import (
	"teslakit/pkg/types"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewTeslaDataHandler(t *testing.T) {
	config := &types.Config{}
	vehicleDataStore := types.NewVehicleDataStore()
	app := &SlackApp{
		vehicleDataStore: vehicleDataStore,
	}
	handler := NewTeslaDataHandler(config, app)
	assert.NotNil(t, handler, "Expected non-nil handler")
	assert.Equal(t, config, handler.config, "Config not properly set")
	assert.Equal(t, app, handler.app, "App not properly set")
}

func TestFormatVehicleStatus(t *testing.T) {
	config := &types.Config{}
	vehicleDataStore := types.NewVehicleDataStore()
	app := &SlackApp{
		vehicleDataStore: vehicleDataStore,
	}
	handler := NewTeslaDataHandler(config, app)

	// Test with nil data
	result := handler.FormatVehicleStatus(nil)
	assert.Equal(t, "❌ No vehicle data available", result, "Expected no data message")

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
	assert.NotEmpty(t, result, "Expected non-empty result")

	// Check for expected content
	assert.Contains(t, result, "75%", "Result should contain '75%'")
	assert.Contains(t, result, "300.5 km", "Result should contain '300.5 km'")
	assert.Contains(t, result, "22.5°C", "Result should contain '22.5°C'")
	assert.Contains(t, result, "18.0°C", "Result should contain '18.0°C'")
	assert.Contains(t, result, "2.80 bar", "Result should contain '2.80 bar'")
	assert.Contains(t, result, "2.70 bar", "Result should contain '2.70 bar'")
}

func TestFormatAlert(t *testing.T) {
	config := &types.Config{}
	vehicleDataStore := types.NewVehicleDataStore()
	app := &SlackApp{
		vehicleDataStore: vehicleDataStore,
	}
	handler := NewTeslaDataHandler(config, app)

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

		assert.Contains(t, result, tc.emoji, "Alert should contain emoji '%s' for type '%s'", tc.emoji, tc.alertType)

		assert.Contains(t, result, tc.title, "Alert should contain title '%s' for type '%s'", tc.title, tc.alertType)

		assert.Contains(t, result, tc.message, "Alert should contain message '%s'", tc.message)
	}
}

func TestParseMQTTData(t *testing.T) {
	config := &types.Config{}
	vehicleDataStore := types.NewVehicleDataStore()
	app := &SlackApp{
		vehicleDataStore: vehicleDataStore,
	}
	handler := NewTeslaDataHandler(config, app)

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
		assert.NotNil(t, data, "Expected non-nil data for topic %s", tc.topic)

		// Check specific field based on test case
		switch tc.field {
		case "BatteryLevel":
			assert.Equal(t, tc.value.(int), data.BatteryLevel, "Expected BatteryLevel %d, got %d", tc.value.(int), data.BatteryLevel)
		case "EstRange":
			assert.Equal(t, tc.value.(float64), data.EstRange, "Expected EstRange %f, got %f", tc.value.(float64), data.EstRange)
		case "ChargeState":
			assert.Equal(t, tc.value.(string), data.ChargeState, "Expected ChargeState %s, got %s", tc.value.(string), data.ChargeState)
		case "InteriorTemp":
			assert.Equal(t, tc.value.(float64), data.InteriorTemp, "Expected InteriorTemp %f, got %f", tc.value.(float64), data.InteriorTemp)
		case "TirePressureFL":
			assert.Equal(t, tc.value.(float64), data.TirePressureFL, "Expected TirePressureFL %f, got %f", tc.value.(float64), data.TirePressureFL)
		}
	}
}

func TestGetVehicleStatusCommand(t *testing.T) {
	config := &types.Config{}
	vehicleDataStore := types.NewVehicleDataStore()
	app := &SlackApp{
		vehicleDataStore: vehicleDataStore,
	}
	handler := NewTeslaDataHandler(config, app)
	result := handler.GetVehicleStatusCommand()

	assert.NotEmpty(t, result, "Expected non-empty result")

	assert.Contains(t, result, "Tesla Vehicle Status", "Result should contain 'Tesla Vehicle Status'")
	assert.Contains(t, result, "No vehicle data available", "Result should contain 'No vehicle data available'")
}

func TestHandleTeslaSubcommand(t *testing.T) {
	config := &types.Config{}
	vehicleDataStore := types.NewVehicleDataStore()
	app := &SlackApp{
		vehicleDataStore: vehicleDataStore,
	}
	handler := NewTeslaDataHandler(config, app)

	testCases := []struct {
		subcommand string
		expected   string
	}{
		{"alerts", "Recent Tesla Alerts"},
		{"config", "Tesla Monitoring Configuration"},
		{"help", "Tesla Command Help"},
		{"", "No vehicle data available"},        // default case
		{"unknown", "No vehicle data available"}, // default case
	}

	for _, tc := range testCases {
		result := handler.HandleTeslaSubcommand(tc.subcommand)
		if tc.subcommand == "" || tc.subcommand == "unknown" {
			assert.Contains(t, result, "Tesla Vehicle Status", "Subcommand '%s' should contain 'Tesla Vehicle Status'", tc.subcommand)
			assert.Contains(t, result, "No vehicle data available", "Subcommand '%s' should contain 'No vehicle data available'", tc.subcommand)
		} else {
			assert.Contains(t, result, tc.expected, "Subcommand '%s' should contain '%s'", tc.subcommand, tc.expected)
		}
	}
}
