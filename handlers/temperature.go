package handlers

import (
	"fmt"
	"log"
	"strconv"
	"sync"
)

// TemperatureHandler checks for high interior temperature.
type TemperatureHandler struct {
	deps        *SharedDependencies
	lastAlerted *float64   // Internal state for this handler
	mu          sync.Mutex // Mutex for this handler's state
}

// NewTemperatureHandler creates a new TemperatureHandler.
func NewTemperatureHandler(deps *SharedDependencies) *TemperatureHandler {
	return &TemperatureHandler{
		deps: deps,
	}
}

// Handle processes MQTT messages for interior temperature alerts.
func (h *TemperatureHandler) Handle(topic string, payload string) {
	if topic != h.deps.Config.MQTT.Topic+"/inside_temp" {
		return
	}

	currentTemp, err := strconv.ParseFloat(payload, 64)
	if err != nil {
		log.Printf("Failed to parse current interior temperature: %v", err)
		return
	}

	thresholdC := float64(h.deps.Config.Alerts.InteriorTemp.ThresholdC)
	increment := float64(h.deps.Config.Alerts.InteriorTemp.Increment)

	h.mu.Lock()
	defer h.mu.Unlock()

	// reset last alert if temperature is below threshold
	if currentTemp <= thresholdC && h.lastAlerted != nil {
		h.lastAlerted = nil
		return
	}

	if currentTemp > thresholdC &&
		(h.lastAlerted == nil || currentTemp-*h.lastAlerted >= increment) {

		h.lastAlerted = &currentTemp

		// Get vehicle data for additional insights
		vehicleData := h.deps.VehicleDataStore.GetVehicleData()

		mainMessage := fmt.Sprintf("Model X Interior Temperature 🤒 %.2f°C", currentTemp)
		var contextLines []string

		if vehicleData != nil {
			contextLines = append(contextLines, vehicleData.GetOpeningsStatus())
			contextLines = append(contextLines, vehicleData.GetSecurityStatus())

			if vehicleData.IsClimateOn {
				contextLines = append(contextLines, "Climate is ON")
			} else {
				contextLines = append(contextLines, "Climate is OFF")
			}
		}

		message := formatAlertWithContext(mainMessage, contextLines...)
		h.deps.AlertFunc(message)
	}
}
