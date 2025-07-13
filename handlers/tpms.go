package handlers

import (
	"fmt"
	"log"
	"math"
	"strconv"
	"strings"
	"sync"
)

// TPMSHandler checks for low tire pressure and significant deviation.
type TPMSHandler struct {
	deps *SharedDependencies
	data map[string]string // Internal state for this handler
	mu   sync.Mutex        // Mutex for this handler's state
}

// NewTPMSHandler creates a new TPMSHandler.
func NewTPMSHandler(deps *SharedDependencies) *TPMSHandler {
	return &TPMSHandler{
		deps: deps,
		data: make(map[string]string),
	}
}

// Handle processes MQTT messages for TPMS alerts.
func (h *TPMSHandler) Handle(topic string, payload string) {
	TPMS_TOPICS := []string{
		h.deps.Config.MQTT.Topic + "/tpms_soft_warning_fl",
		h.deps.Config.MQTT.Topic + "/tpms_soft_warning_rl",
		h.deps.Config.MQTT.Topic + "/tpms_soft_warning_fr",
		h.deps.Config.MQTT.Topic + "/tpms_soft_warning_rr",
		h.deps.Config.MQTT.Topic + "/tpms_pressure_fl",
		h.deps.Config.MQTT.Topic + "/tpms_pressure_rl",
		h.deps.Config.MQTT.Topic + "/tpms_pressure_fr",
		h.deps.Config.MQTT.Topic + "/tpms_pressure_rr",
	}

	isTPMSTopic := false
	for _, t := range TPMS_TOPICS {
		if topic == t {
			isTPMSTopic = true
			break
		}
	}
	if !isTPMSTopic {
		return
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	h.data[topic] = payload

	hasAllData := true
	for _, t := range TPMS_TOPICS {
		if h.data[t] == "" {
			hasAllData = false
			break
		}
	}

	if !hasAllData {
		return
	}

	pressures := make(map[string]float64)
	var parseErr error
	pressures["fl"], parseErr = strconv.ParseFloat(h.data[h.deps.Config.MQTT.Topic+"/tpms_pressure_fl"], 64)
	if parseErr != nil {
		log.Printf("Error parsing TPMS FL pressure: %v", parseErr)
		return
	}
	pressures["fr"], parseErr = strconv.ParseFloat(h.data[h.deps.Config.MQTT.Topic+"/tpms_pressure_fr"], 64)
	if parseErr != nil {
		log.Printf("Error parsing TPMS FR pressure: %v", parseErr)
		return
	}
	pressures["rl"], parseErr = strconv.ParseFloat(h.data[h.deps.Config.MQTT.Topic+"/tpms_pressure_rl"], 64)
	if parseErr != nil {
		log.Printf("Error parsing TPMS RL pressure: %v", parseErr)
		return
	}
	pressures["rr"], parseErr = strconv.ParseFloat(h.data[h.deps.Config.MQTT.Topic+"/tpms_pressure_rr"], 64)
	if parseErr != nil {
		log.Printf("Error parsing TPMS RR pressure: %v", parseErr)
		return
	}

	tireNames := map[string]string{"fl": "Front Left", "fr": "Front Right", "rl": "Rear Left", "rr": "Rear Right"}

	var alertReasons []string

	// Check 1: Absolute Low Pressure
	for tire, pressure := range pressures {
		if pressure < h.deps.Config.Alerts.TPMS.LowPressureBar {
			alertReasons = append(alertReasons, fmt.Sprintf("Low Pressure: %s is at %.2f BAR.", tireNames[tire], pressure))
		}
	}

	// Check 2: Significant Deviation from Average
	sum := 0.0
	for _, p := range pressures {
		sum += p
	}
	avg := sum / float64(len(pressures))

	for tire, pressure := range pressures {
		if math.Abs(pressure-avg) > h.deps.Config.Alerts.TPMS.DeviationBar {
			alertReasons = append(alertReasons, fmt.Sprintf("Pressure Deviation: %s (%.2f BAR) vs avg (%.2f BAR).", tireNames[tire], pressure, avg))
		}
	}

	if len(alertReasons) > 0 {
		// Get vehicle data for additional insights
		vehicleData := h.deps.VehicleDataStore.GetVehicleData()
		var message string
		if vehicleData != nil {
			message = fmt.Sprintf("Model X TPMS Alert ⚠️\n- %s\n• %s\n• %s", 
				strings.Join(alertReasons, "\n- "),
				vehicleData.GetOpeningsStatus(),
				vehicleData.GetSecurityStatus())
		} else {
			message = fmt.Sprintf("Model X TPMS Alert ⚠️\n- %s", strings.Join(alertReasons, "\n- "))
		}
		
		h.deps.AlertFunc(message)
		h.data = make(map[string]string) // Clear TPMS data after alert
	}
}
