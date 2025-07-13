package handlers

import (
	"log"
	"strconv"
	"strings"
)

// VehicleDataHandler handles all MQTT messages and updates the shared vehicle data store
type VehicleDataHandler struct {
	deps *SharedDependencies
}

// NewVehicleDataHandler creates a new VehicleDataHandler
func NewVehicleDataHandler(deps *SharedDependencies) *VehicleDataHandler {
	return &VehicleDataHandler{
		deps: deps,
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

	// Update the vehicle data store based on the field
	switch field {
	// Basic vehicle info
	case "display_name":
		h.deps.VehicleDataStore.UpdateField("display_name", payload)
		log.Printf("Updated display_name: %s", payload)
	case "model":
		h.deps.VehicleDataStore.UpdateField("model", payload)
		log.Printf("Updated model: %s", payload)
	case "version":
		h.deps.VehicleDataStore.UpdateField("version", payload)
		log.Printf("Updated version: %s", payload)
	case "trim_badging":
		h.deps.VehicleDataStore.UpdateField("trim_badging", payload)
		log.Printf("Updated trim_badging: %s", payload)
	case "exterior_color":
		h.deps.VehicleDataStore.UpdateField("exterior_color", payload)
		log.Printf("Updated exterior_color: %s", payload)
	case "spoiler_type":
		h.deps.VehicleDataStore.UpdateField("spoiler_type", payload)
		log.Printf("Updated spoiler_type: %s", payload)
	case "wheel_type":
		h.deps.VehicleDataStore.UpdateField("wheel_type", payload)
		log.Printf("Updated wheel_type: %s", payload)

	// Battery and charging
	case "battery_level":
		if val, err := strconv.Atoi(payload); err == nil {
			h.deps.VehicleDataStore.UpdateField("battery_level", val)
			log.Printf("Updated battery_level: %d", val)
		}
	case "usable_battery_level":
		if val, err := strconv.Atoi(payload); err == nil {
			h.deps.VehicleDataStore.UpdateField("usable_battery_level", val)
			log.Printf("Updated usable_battery_level: %d", val)
		}
	case "est_battery_range_km":
		if val, err := strconv.ParseFloat(payload, 64); err == nil {
			h.deps.VehicleDataStore.UpdateField("est_battery_range_km", val)
			log.Printf("Updated est_battery_range_km: %.2f km", val)
		}
	case "ideal_battery_range_km":
		if val, err := strconv.ParseFloat(payload, 64); err == nil {
			h.deps.VehicleDataStore.UpdateField("ideal_battery_range_km", val)
			log.Printf("Updated ideal_battery_range_km: %.2f km", val)
		}
	case "rated_battery_range_km":
		if val, err := strconv.ParseFloat(payload, 64); err == nil {
			h.deps.VehicleDataStore.UpdateField("rated_battery_range_km", val)
			log.Printf("Updated rated_battery_range_km: %.2f km", val)
		}
	case "charging_state":
		h.deps.VehicleDataStore.UpdateField("charging_state", payload)
		log.Printf("Updated charging_state: %s", payload)
	case "charge_limit_soc":
		if val, err := strconv.Atoi(payload); err == nil {
			h.deps.VehicleDataStore.UpdateField("charge_limit_soc", val)
			log.Printf("Updated charge_limit_soc: %d", val)
		}
	case "charge_current_request":
		if val, err := strconv.Atoi(payload); err == nil {
			h.deps.VehicleDataStore.UpdateField("charge_current_request", val)
			log.Printf("Updated charge_current_request: %d", val)
		}
	case "charge_current_request_max":
		if val, err := strconv.Atoi(payload); err == nil {
			h.deps.VehicleDataStore.UpdateField("charge_current_request_max", val)
			log.Printf("Updated charge_current_request_max: %d", val)
		}
	case "charge_energy_added":
		if val, err := strconv.ParseFloat(payload, 64); err == nil {
			h.deps.VehicleDataStore.UpdateField("charge_energy_added", val)
			log.Printf("Updated charge_energy_added: %.2f kWh", val)
		}
	case "time_to_full_charge":
		if val, err := strconv.ParseFloat(payload, 64); err == nil {
			h.deps.VehicleDataStore.UpdateField("time_to_full_charge", val)
			log.Printf("Updated time_to_full_charge: %.2f hours", val)
		}
	case "charger_actual_current":
		if val, err := strconv.Atoi(payload); err == nil {
			h.deps.VehicleDataStore.UpdateField("charger_actual_current", val)
			log.Printf("Updated charger_actual_current: %d A", val)
		}
	case "charger_power":
		if val, err := strconv.Atoi(payload); err == nil {
			h.deps.VehicleDataStore.UpdateField("charger_power", val)
			log.Printf("Updated charger_power: %d kW", val)
		}
	case "charger_voltage":
		if val, err := strconv.Atoi(payload); err == nil {
			h.deps.VehicleDataStore.UpdateField("charger_voltage", val)
			log.Printf("Updated charger_voltage: %d V", val)
		}
	case "plugged_in":
		if val, err := strconv.ParseBool(payload); err == nil {
			h.deps.VehicleDataStore.UpdateField("plugged_in", val)
			log.Printf("Updated plugged_in: %t", val)
		}
	case "charge_port_door_open":
		if val, err := strconv.ParseBool(payload); err == nil {
			h.deps.VehicleDataStore.UpdateField("charge_port_door_open", val)
			log.Printf("Updated charge_port_door_open: %t", val)
		}

	// Temperature and climate
	case "inside_temp":
		if val, err := strconv.ParseFloat(payload, 64); err == nil {
			h.deps.VehicleDataStore.UpdateField("inside_temp", val)
			log.Printf("Updated inside_temp: %.2f°C", val)
		}
	case "outside_temp":
		if val, err := strconv.ParseFloat(payload, 64); err == nil {
			h.deps.VehicleDataStore.UpdateField("outside_temp", val)
			log.Printf("Updated outside_temp: %.2f°C", val)
		}
	case "climate_keeper_mode":
		h.deps.VehicleDataStore.UpdateField("climate_keeper_mode", payload)
		log.Printf("Updated climate_keeper_mode: %s", payload)
	case "is_climate_on":
		if val, err := strconv.ParseBool(payload); err == nil {
			h.deps.VehicleDataStore.UpdateField("is_climate_on", val)
			log.Printf("Updated is_climate_on: %t", val)
		}
	case "is_preconditioning":
		if val, err := strconv.ParseBool(payload); err == nil {
			h.deps.VehicleDataStore.UpdateField("is_preconditioning", val)
			log.Printf("Updated is_preconditioning: %t", val)
		}

	// TPMS
	case "tpms_pressure_fl":
		if val, err := strconv.ParseFloat(payload, 64); err == nil {
			h.deps.VehicleDataStore.UpdateField("tpms_pressure_fl", val)
			log.Printf("Updated tpms_pressure_fl: %.2f bar", val)
		}
	case "tpms_pressure_fr":
		if val, err := strconv.ParseFloat(payload, 64); err == nil {
			h.deps.VehicleDataStore.UpdateField("tpms_pressure_fr", val)
			log.Printf("Updated tpms_pressure_fr: %.2f bar", val)
		}
	case "tpms_pressure_rl":
		if val, err := strconv.ParseFloat(payload, 64); err == nil {
			h.deps.VehicleDataStore.UpdateField("tpms_pressure_rl", val)
			log.Printf("Updated tpms_pressure_rl: %.2f bar", val)
		}
	case "tpms_pressure_rr":
		if val, err := strconv.ParseFloat(payload, 64); err == nil {
			h.deps.VehicleDataStore.UpdateField("tpms_pressure_rr", val)
			log.Printf("Updated tpms_pressure_rr: %.2f bar", val)
		}
	case "tpms_soft_warning_fl":
		if val, err := strconv.ParseBool(payload); err == nil {
			h.deps.VehicleDataStore.UpdateField("tpms_soft_warning_fl", val)
			log.Printf("Updated tpms_soft_warning_fl: %t", val)
		}
	case "tpms_soft_warning_fr":
		if val, err := strconv.ParseBool(payload); err == nil {
			h.deps.VehicleDataStore.UpdateField("tpms_soft_warning_fr", val)
			log.Printf("Updated tpms_soft_warning_fr: %t", val)
		}
	case "tpms_soft_warning_rl":
		if val, err := strconv.ParseBool(payload); err == nil {
			h.deps.VehicleDataStore.UpdateField("tpms_soft_warning_rl", val)
			log.Printf("Updated tpms_soft_warning_rl: %t", val)
		}
	case "tpms_soft_warning_rr":
		if val, err := strconv.ParseBool(payload); err == nil {
			h.deps.VehicleDataStore.UpdateField("tpms_soft_warning_rr", val)
			log.Printf("Updated tpms_soft_warning_rr: %t", val)
		}

	// Location and movement
	case "latitude":
		if val, err := strconv.ParseFloat(payload, 64); err == nil {
			h.deps.VehicleDataStore.UpdateField("latitude", val)
			log.Printf("Updated latitude: %.6f", val)
		}
	case "longitude":
		if val, err := strconv.ParseFloat(payload, 64); err == nil {
			h.deps.VehicleDataStore.UpdateField("longitude", val)
			log.Printf("Updated longitude: %.6f", val)
		}
	case "elevation":
		if val, err := strconv.ParseFloat(payload, 64); err == nil {
			h.deps.VehicleDataStore.UpdateField("elevation", val)
			log.Printf("Updated elevation: %.1f m", val)
		}
	case "speed":
		if val, err := strconv.ParseFloat(payload, 64); err == nil {
			h.deps.VehicleDataStore.UpdateField("speed", val)
			log.Printf("Updated speed: %.1f km/h", val)
		}
	case "power":
		if val, err := strconv.ParseFloat(payload, 64); err == nil {
			h.deps.VehicleDataStore.UpdateField("power", val)
			log.Printf("Updated power: %.1f kW", val)
		}
	case "heading":
		if val, err := strconv.Atoi(payload); err == nil {
			h.deps.VehicleDataStore.UpdateField("heading", val)
			log.Printf("Updated heading: %d°", val)
		}
	case "shift_state":
		h.deps.VehicleDataStore.UpdateField("shift_state", payload)
		log.Printf("Updated shift_state: %s", payload)
	case "odometer":
		if val, err := strconv.ParseFloat(payload, 64); err == nil {
			h.deps.VehicleDataStore.UpdateField("odometer", val)
			log.Printf("Updated odometer: %.2f km", val)
		}

	// Vehicle state and security
	case "state":
		h.deps.VehicleDataStore.UpdateField("state", payload)
		log.Printf("Updated state: %s", payload)
	case "healthy":
		if val, err := strconv.ParseBool(payload); err == nil {
			h.deps.VehicleDataStore.UpdateField("healthy", val)
			log.Printf("Updated healthy: %t", val)
		}
	case "locked":
		if val, err := strconv.ParseBool(payload); err == nil {
			h.deps.VehicleDataStore.UpdateField("locked", val)
			log.Printf("Updated locked: %t", val)
		}
	case "is_user_present":
		if val, err := strconv.ParseBool(payload); err == nil {
			h.deps.VehicleDataStore.UpdateField("is_user_present", val)
			log.Printf("Updated is_user_present: %t", val)
		}
	case "center_display_state":
		if val, err := strconv.Atoi(payload); err == nil {
			h.deps.VehicleDataStore.UpdateField("center_display_state", val)
			log.Printf("Updated center_display_state: %d", val)
		}
	case "update_available":
		if val, err := strconv.ParseBool(payload); err == nil {
			h.deps.VehicleDataStore.UpdateField("update_available", val)
			log.Printf("Updated update_available: %t", val)
		}

	// Doors and openings
	case "driver_front_door_open":
		if val, err := strconv.ParseBool(payload); err == nil {
			h.deps.VehicleDataStore.UpdateField("driver_front_door_open", val)
			log.Printf("Updated driver_front_door_open: %t", val)
		}
	case "driver_rear_door_open":
		if val, err := strconv.ParseBool(payload); err == nil {
			h.deps.VehicleDataStore.UpdateField("driver_rear_door_open", val)
			log.Printf("Updated driver_rear_door_open: %t", val)
		}
	case "passenger_front_door_open":
		if val, err := strconv.ParseBool(payload); err == nil {
			h.deps.VehicleDataStore.UpdateField("passenger_front_door_open", val)
			log.Printf("Updated passenger_front_door_open: %t", val)
		}
	case "passenger_rear_door_open":
		if val, err := strconv.ParseBool(payload); err == nil {
			h.deps.VehicleDataStore.UpdateField("passenger_rear_door_open", val)
			log.Printf("Updated passenger_rear_door_open: %t", val)
		}
	case "doors_open":
		if val, err := strconv.ParseBool(payload); err == nil {
			h.deps.VehicleDataStore.UpdateField("doors_open", val)
			log.Printf("Updated doors_open: %t", val)
		}
	case "frunk_open":
		if val, err := strconv.ParseBool(payload); err == nil {
			h.deps.VehicleDataStore.UpdateField("frunk_open", val)
			log.Printf("Updated frunk_open: %t", val)
		}
	case "trunk_open":
		if val, err := strconv.ParseBool(payload); err == nil {
			h.deps.VehicleDataStore.UpdateField("trunk_open", val)
			log.Printf("Updated trunk_open: %t", val)
		}
	case "windows_open":
		if val, err := strconv.ParseBool(payload); err == nil {
			h.deps.VehicleDataStore.UpdateField("windows_open", val)
			log.Printf("Updated windows_open: %t", val)
		}

	// Metadata
	case "since":
		h.deps.VehicleDataStore.UpdateField("since", payload)
		log.Printf("Updated since: %s", payload)
	}
}
