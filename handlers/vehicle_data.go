package handlers

import (
	"log"
	"strconv"
	"strings"
)

// FieldProcessor defines how to process a specific field type
type FieldProcessor func(payload string) (interface{}, error)

// Field processors for different data types
var (
	stringProcessor = func(payload string) (interface{}, error) {
		return payload, nil
	}

	intProcessor = func(payload string) (interface{}, error) {
		return strconv.Atoi(payload)
	}

	float64Processor = func(payload string) (interface{}, error) {
		return strconv.ParseFloat(payload, 64)
	}

	boolProcessor = func(payload string) (interface{}, error) {
		return strconv.ParseBool(payload)
	}
)

// VehicleDataHandler handles all MQTT messages and updates the shared vehicle data store
type VehicleDataHandler struct {
	deps       *SharedDependencies
	processors map[string]FieldProcessor // Field name to processor mapping
}

// NewVehicleDataHandler creates a new VehicleDataHandler
func NewVehicleDataHandler(deps *SharedDependencies) *VehicleDataHandler {
	// Initialize field processors mapping
	processors := map[string]FieldProcessor{
		// Basic vehicle info (strings)
		"display_name":        stringProcessor,
		"model":               stringProcessor,
		"version":             stringProcessor,
		"trim_badging":        stringProcessor,
		"exterior_color":      stringProcessor,
		"spoiler_type":        stringProcessor,
		"wheel_type":          stringProcessor,
		"charging_state":      stringProcessor,
		"climate_keeper_mode": stringProcessor,
		"shift_state":         stringProcessor,
		"state":               stringProcessor,
		"since":               stringProcessor,

		// Integer fields
		"battery_level":              intProcessor,
		"usable_battery_level":       intProcessor,
		"charge_limit_soc":           intProcessor,
		"charge_current_request":     intProcessor,
		"charge_current_request_max": intProcessor,
		"charger_actual_current":     intProcessor,
		"charger_power":              intProcessor,
		"charger_voltage":            intProcessor,
		"heading":                    intProcessor,
		"center_display_state":       intProcessor,

		// Float64 fields
		"est_battery_range_km":   float64Processor,
		"ideal_battery_range_km": float64Processor,
		"rated_battery_range_km": float64Processor,
		"charge_energy_added":    float64Processor,
		"time_to_full_charge":    float64Processor,
		"inside_temp":            float64Processor,
		"outside_temp":           float64Processor,
		"tpms_pressure_fl":       float64Processor,
		"tpms_pressure_fr":       float64Processor,
		"tpms_pressure_rl":       float64Processor,
		"tpms_pressure_rr":       float64Processor,
		"latitude":               float64Processor,
		"longitude":              float64Processor,
		"elevation":              float64Processor,
		"speed":                  float64Processor,
		"power":                  float64Processor,
		"odometer":               float64Processor,

		// Boolean fields
		"plugged_in":                boolProcessor,
		"charge_port_door_open":     boolProcessor,
		"is_climate_on":             boolProcessor,
		"is_preconditioning":        boolProcessor,
		"tpms_soft_warning_fl":      boolProcessor,
		"tpms_soft_warning_fr":      boolProcessor,
		"tpms_soft_warning_rl":      boolProcessor,
		"tpms_soft_warning_rr":      boolProcessor,
		"healthy":                   boolProcessor,
		"locked":                    boolProcessor,
		"is_user_present":           boolProcessor,
		"update_available":          boolProcessor,
		"driver_front_door_open":    boolProcessor,
		"driver_rear_door_open":     boolProcessor,
		"passenger_front_door_open": boolProcessor,
		"passenger_rear_door_open":  boolProcessor,
		"doors_open":                boolProcessor,
		"frunk_open":                boolProcessor,
		"trunk_open":                boolProcessor,
		"windows_open":              boolProcessor,
	}

	return &VehicleDataHandler{
		deps:       deps,
		processors: processors,
	}
}

// Handle processes all MQTT messages and updates the vehicle data store
func (h *VehicleDataHandler) Handle(topic string, payload string) {
	// Parse the topic to extract the field name
	topicParts := strings.Split(topic, "/")
	if len(topicParts) < 4 {
		return
	}

	// Extract the data field from topic (e.g., teslamate/cars/1/battery_level)
	field := topicParts[3]

	// Look up the processor for this field
	processor, exists := h.processors[field]
	if !exists {
		// Field not recognized, skip silently
		return
	}

	// Process the payload using the appropriate processor
	value, err := processor(payload)
	if err != nil {
		log.Printf("Failed to parse %s value '%s': %v", field, payload, err)
		return
	}

	// Update the vehicle data store
	h.deps.VehicleDataStore.UpdateField(field, value)
	log.Printf("Updated %s: %v", field, value)
}
