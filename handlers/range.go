package handlers

import (
	"fmt"
	"log"
	"strconv"
	"sync"
)

// RangeHandler handles alerts for low battery range.
type RangeHandler struct {
	deps        *SharedDependencies
	lastAlerted *float64   // Internal state for this handler
	mu          sync.Mutex // Mutex for this handler's state
}

// NewRangeHandler creates a new RangeHandler.
func NewRangeHandler(deps *SharedDependencies) *RangeHandler {
	return &RangeHandler{
		deps: deps,
	}
}

// Handle processes MQTT messages for low range alerts.
func (h *RangeHandler) Handle(topic string, payload string) {
	if topic != h.deps.Config.MQTT.Topic+"/est_battery_range_km" {
		return
	}

	currentRange, err := strconv.ParseFloat(payload, 64)
	if err != nil {
		log.Printf("Failed to parse current range: %v", err)
		return
	}

	thresholdKm := float64(h.deps.Config.Alerts.Range.ThresholdKm)
	increment := float64(h.deps.Config.Alerts.Range.Increment)

	h.mu.Lock()
	defer h.mu.Unlock()

	if currentRange < thresholdKm &&
		(h.lastAlerted == nil || *h.lastAlerted-currentRange >= increment) {

		h.lastAlerted = &currentRange

		// Get vehicle data for additional insights
		vehicleData := h.deps.VehicleDataStore.GetVehicleData()
		var message string
		if vehicleData != nil {
			message = fmt.Sprintf("Model X Low Range 🪫 %.2f KM\n• %s\n• %s",
				currentRange,
				vehicleData.GetOpeningsStatus(),
				vehicleData.GetSecurityStatus())

			if chargingInfo := vehicleData.GetChargingInsights(); chargingInfo != "" {
				message += "\n• " + chargingInfo
			}
		} else {
			message = fmt.Sprintf("Model X Low Range 🪫 %.2f KM", currentRange)
		}

		h.deps.AlertFunc(message)
	}
}
