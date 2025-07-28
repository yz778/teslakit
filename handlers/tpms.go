package handlers

import (
	"fmt"
	"log"
	"math"
	"strconv"
	"sync"
)

// TPMSData holds parsed TPMS values for efficient processing
type TPMSData struct {
	PressureFL    float64
	PressureFR    float64
	PressureRL    float64
	PressureRR    float64
	SoftWarningFL bool
	SoftWarningFR bool
	SoftWarningRL bool
	SoftWarningRR bool
	HasAllData    bool
}

// TPMSHandler checks for low tire pressure and significant deviation.
type TPMSHandler struct {
	deps       *SharedDependencies
	data       *TPMSData           // Structured data storage
	tpmsTopics map[string]struct{} // O(1) topic lookup
	mu         sync.Mutex          // Mutex for this handler's state

	lastAlerted bool // tracks if alert is currently active
}

// NewTPMSHandler creates a new TPMSHandler.
func NewTPMSHandler(deps *SharedDependencies) *TPMSHandler {
	tpmsTopics := map[string]struct{}{
		deps.Config.MQTT.Topic + "/tpms_soft_warning_fl": {},
		deps.Config.MQTT.Topic + "/tpms_soft_warning_rl": {},
		deps.Config.MQTT.Topic + "/tpms_soft_warning_fr": {},
		deps.Config.MQTT.Topic + "/tpms_soft_warning_rr": {},
		deps.Config.MQTT.Topic + "/tpms_pressure_fl":     {},
		deps.Config.MQTT.Topic + "/tpms_pressure_rl":     {},
		deps.Config.MQTT.Topic + "/tpms_pressure_fr":     {},
		deps.Config.MQTT.Topic + "/tpms_pressure_rr":     {},
	}

	return &TPMSHandler{
		deps:       deps,
		data:       &TPMSData{},
		tpmsTopics: tpmsTopics,
	}
}

// Handle processes MQTT messages for TPMS alerts.
func (h *TPMSHandler) Handle(topic string, payload string) {
	// O(1) topic lookup
	if _, exists := h.tpmsTopics[topic]; !exists {
		return
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	// Parse and store values immediately based on topic
	switch topic {
	case h.deps.Config.MQTT.Topic + "/tpms_pressure_fl":
		if val, err := strconv.ParseFloat(payload, 64); err == nil {
			h.data.PressureFL = val
		} else {
			log.Printf("Error parsing TPMS FL pressure: %v", err)
			return
		}
	case h.deps.Config.MQTT.Topic + "/tpms_pressure_fr":
		if val, err := strconv.ParseFloat(payload, 64); err == nil {
			h.data.PressureFR = val
		} else {
			log.Printf("Error parsing TPMS FR pressure: %v", err)
			return
		}
	case h.deps.Config.MQTT.Topic + "/tpms_pressure_rl":
		if val, err := strconv.ParseFloat(payload, 64); err == nil {
			h.data.PressureRL = val
		} else {
			log.Printf("Error parsing TPMS RL pressure: %v", err)
			return
		}
	case h.deps.Config.MQTT.Topic + "/tpms_pressure_rr":
		if val, err := strconv.ParseFloat(payload, 64); err == nil {
			h.data.PressureRR = val
		} else {
			log.Printf("Error parsing TPMS RR pressure: %v", err)
			return
		}
	case h.deps.Config.MQTT.Topic + "/tpms_soft_warning_fl":
		if val, err := strconv.ParseBool(payload); err == nil {
			h.data.SoftWarningFL = val
		} else {
			log.Printf("Error parsing TPMS FL soft warning: %v", err)
			return
		}
	case h.deps.Config.MQTT.Topic + "/tpms_soft_warning_fr":
		if val, err := strconv.ParseBool(payload); err == nil {
			h.data.SoftWarningFR = val
		} else {
			log.Printf("Error parsing TPMS FR soft warning: %v", err)
			return
		}
	case h.deps.Config.MQTT.Topic + "/tpms_soft_warning_rl":
		if val, err := strconv.ParseBool(payload); err == nil {
			h.data.SoftWarningRL = val
		} else {
			log.Printf("Error parsing TPMS RL soft warning: %v", err)
			return
		}
	case h.deps.Config.MQTT.Topic + "/tpms_soft_warning_rr":
		if val, err := strconv.ParseBool(payload); err == nil {
			h.data.SoftWarningRR = val
		} else {
			log.Printf("Error parsing TPMS RR soft warning: %v", err)
			return
		}
	}

	// Check if we have all required data (non-zero pressures indicate data received)
	h.data.HasAllData = h.data.PressureFL > 0 && h.data.PressureFR > 0 &&
		h.data.PressureRL > 0 && h.data.PressureRR > 0

	if !h.data.HasAllData {
		return
	}

	// Create pressures map for existing logic compatibility
	pressures := map[string]float64{
		"fl": h.data.PressureFL,
		"fr": h.data.PressureFR,
		"rl": h.data.PressureRL,
		"rr": h.data.PressureRR,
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

	// Check 3: Soft Warnings
	if h.data.SoftWarningFL {
		alertReasons = append(alertReasons, "Soft Warning: Front Left tire.")
	}
	if h.data.SoftWarningFR {
		alertReasons = append(alertReasons, "Soft Warning: Front Right tire.")
	}
	if h.data.SoftWarningRL {
		alertReasons = append(alertReasons, "Soft Warning: Rear Left tire.")
	}
	if h.data.SoftWarningRR {
		alertReasons = append(alertReasons, "Soft Warning: Rear Right tire.")
	}

	if len(alertReasons) > 0 {
		if !h.lastAlerted {
			// Alert newly triggered
			vehicleData := h.deps.VehicleDataStore.GetVehicleData()

			title := "Model X TPMS Alert ⚠️"
			var contextLines []string

			if vehicleData != nil {
				contextLines = append(contextLines, vehicleData.GetOpeningsStatus())
				contextLines = append(contextLines, vehicleData.GetSecurityStatus())
			}

			message := formatListAlert(title, alertReasons, contextLines...)
			h.deps.AlertFunc(message)

			h.lastAlerted = true
		}

	} else {
		if h.lastAlerted {
			h.lastAlerted = false
			h.data = &TPMSData{} // Reset TPMS data
		}
	}
}
