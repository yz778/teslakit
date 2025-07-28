package handlers

import (
	"log"
	"strconv"
	"strings"
)

// FieldProcessor defines how to process a specific field type
type FieldProcessor func(payload string) (interface{}, error)

func stringProcessor(payload string) (interface{}, error) {
	return payload, nil
}

func intProcessor(payload string) (interface{}, error) {
	return strconv.Atoi(payload)
}

func float64Processor(payload string) (interface{}, error) {
	return strconv.ParseFloat(payload, 64)
}

func boolProcessor(payload string) (interface{}, error) {
	return strconv.ParseBool(payload)
}

var (
	stringFields = []string{
		"display_name", "model", "version", "trim_badging", "exterior_color",
		"spoiler_type", "wheel_type", "charging_state", "climate_keeper_mode",
		"shift_state", "state", "since",
	}

	intFields = []string{
		"battery_level", "usable_battery_level", "charge_limit_soc",
		"charge_current_request", "charge_current_request_max", "charger_actual_current",
		"charger_power", "charger_voltage", "heading", "center_display_state",
	}

	float64Fields = []string{
		"est_battery_range_km", "ideal_battery_range_km", "rated_battery_range_km",
		"charge_energy_added", "time_to_full_charge", "inside_temp", "outside_temp",
		"tpms_pressure_fl", "tpms_pressure_fr", "tpms_pressure_rl", "tpms_pressure_rr",
		"latitude", "longitude", "elevation", "speed", "power", "odometer",
	}

	boolFields = []string{
		"plugged_in", "charge_port_door_open", "is_climate_on", "is_preconditioning",
		"tpms_soft_warning_fl", "tpms_soft_warning_fr", "tpms_soft_warning_rl", "tpms_soft_warning_rr",
		"healthy", "locked", "is_user_present", "update_available", "driver_front_door_open",
		"driver_rear_door_open", "passenger_front_door_open", "passenger_rear_door_open",
		"doors_open", "frunk_open", "trunk_open", "windows_open",
	}
)

func buildProcessors() map[string]FieldProcessor {
	p := make(map[string]FieldProcessor, len(stringFields)+len(intFields)+len(float64Fields)+len(boolFields))
	for _, f := range stringFields {
		p[f] = stringProcessor
	}
	for _, f := range intFields {
		p[f] = intProcessor
	}
	for _, f := range float64Fields {
		p[f] = float64Processor
	}
	for _, f := range boolFields {
		p[f] = boolProcessor
	}
	return p
}

// VehicleDataHandler handles all MQTT messages and updates the shared vehicle data store
type VehicleDataHandler struct {
	deps       *SharedDependencies
	processors map[string]FieldProcessor
}

// NewVehicleDataHandler creates a new VehicleDataHandler
func NewVehicleDataHandler(deps *SharedDependencies) *VehicleDataHandler {
	return &VehicleDataHandler{
		deps:       deps,
		processors: buildProcessors(),
	}
}

func (h *VehicleDataHandler) Handle(topic, payload string) {
	// Parse the topic to extract the field name
	parts := strings.Split(topic, "/")
	if len(parts) < 4 {
		return
	}

	field := parts[3]

	// Early return if payload empty (optional)
	if payload == "" {
		log.Printf("Empty payload for field: %s", field)
		return
	}

	processor, ok := h.processors[field]
	if !ok {
		// Field not recognized, skip silently
		return
	}

	value, err := processor(payload)
	if err != nil {
		log.Printf("Failed to parse %s value '%s': %v", field, payload, err)
		return
	}

	h.deps.VehicleDataStore.UpdateField(field, value)
}
