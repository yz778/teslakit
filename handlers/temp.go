package handlers

import (
	"fmt"
	"log"
	"strconv"
	"sync"
)

// InteriorTempHandler checks for high interior temperature.
type InteriorTempHandler struct {
	deps        *SharedDependencies
	lastAlerted *float64   // Internal state for this handler
	mu          sync.Mutex // Mutex for this handler's state
}

// NewInteriorTempHandler creates a new InteriorTempHandler.
func NewInteriorTempHandler(deps *SharedDependencies) *InteriorTempHandler {
	return &InteriorTempHandler{
		deps: deps,
	}
}

// Handle processes MQTT messages for interior temperature alerts.
func (h *InteriorTempHandler) Handle(topic string, payload string) {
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

	if currentTemp > thresholdC &&
		(h.lastAlerted == nil || currentTemp-*h.lastAlerted >= increment) {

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
