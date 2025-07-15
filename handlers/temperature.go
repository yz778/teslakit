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
	incrementC := float64(h.deps.Config.Alerts.InteriorTemp.Increment)

	h.mu.Lock()
	defer h.mu.Unlock()

	if currentTemp > thresholdC &&
		(h.lastAlerted == nil || currentTemp-*h.lastAlerted >= incrementC) {

		h.lastAlerted = &currentTemp

		// Get vehicle data for additional insights
		vehicleData := h.deps.VehicleDataStore.GetVehicleData()
		var message string
		if vehicleData != nil {
			message = fmt.Sprintf("Model X Interior Temperature 🤒 %.2f°C\n• %s\n• %s",
				currentTemp,
				vehicleData.GetOpeningsStatus(),
				vehicleData.GetSecurityStatus())

			if vehicleData.IsClimateOn {
				message += "\n• Climate is ON"
			} else {
				message += "\n• Climate is OFF"
			}
		} else {
			message = fmt.Sprintf("Model X Interior Temperature 🤒 %.2f°C", currentTemp)
		}

		h.deps.AlertFunc(message)
	}
}
