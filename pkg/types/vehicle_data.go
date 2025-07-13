package types

import (
	"fmt"
	"strings"
	"sync"
	"time"
)

// VehicleData represents Tesla vehicle data structure
type VehicleData struct {
	// Basic vehicle info
	DisplayName    string  `json:"display_name"`
	Model          string  `json:"model"`
	Version        string  `json:"version"`
	TrimBadging    string  `json:"trim_badging"`
	ExteriorColor  string  `json:"exterior_color"`
	SpoilerType    string  `json:"spoiler_type"`
	WheelType      string  `json:"wheel_type"`
	
	// Battery and charging
	BatteryLevel        int     `json:"battery_level"`
	UsableBatteryLevel  int     `json:"usable_battery_level"`
	EstRange            float64 `json:"est_battery_range_km"`
	IdealBatteryRange   float64 `json:"ideal_battery_range_km"`
	RatedBatteryRange   float64 `json:"rated_battery_range_km"`
	ChargeState         string  `json:"charging_state"`
	ChargeLimitSoc      int     `json:"charge_limit_soc"`
	ChargeCurrentReq    int     `json:"charge_current_request"`
	ChargeCurrentReqMax int     `json:"charge_current_request_max"`
	ChargeEnergyAdded   float64 `json:"charge_energy_added"`
	TimeToFullCharge    float64 `json:"time_to_full_charge"`
	ChargerActualCurrent int    `json:"charger_actual_current"`
	ChargerPower        int     `json:"charger_power"`
	ChargerVoltage      int     `json:"charger_voltage"`
	PluggedIn           bool    `json:"plugged_in"`
	ChargePortDoorOpen  bool    `json:"charge_port_door_open"`
	
	// Temperature and climate
	InteriorTemp        float64 `json:"inside_temp"`
	ExteriorTemp        float64 `json:"outside_temp"`
	ClimateKeeperMode   string  `json:"climate_keeper_mode"`
	IsClimateOn         bool    `json:"is_climate_on"`
	IsPreconditioning   bool    `json:"is_preconditioning"`
	
	// TPMS
	TirePressureFL     float64 `json:"tpms_pressure_fl"`
	TirePressureFR     float64 `json:"tpms_pressure_fr"`
	TirePressureRL     float64 `json:"tpms_pressure_rl"`
	TirePressureRR     float64 `json:"tpms_pressure_rr"`
	TpmsSoftWarningFL  bool    `json:"tpms_soft_warning_fl"`
	TpmsSoftWarningFR  bool    `json:"tpms_soft_warning_fr"`
	TpmsSoftWarningRL  bool    `json:"tpms_soft_warning_rl"`
	TpmsSoftWarningRR  bool    `json:"tpms_soft_warning_rr"`
	
	// Location and movement
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
	Elevation   float64 `json:"elevation"`
	Speed       float64 `json:"speed"`
	Power       float64 `json:"power"`
	Heading     int     `json:"heading"`
	ShiftState  string  `json:"shift_state"`
	Odometer    float64 `json:"odometer"`
	
	// Vehicle state and security
	State               string `json:"state"`
	Healthy             bool   `json:"healthy"`
	Locked              bool   `json:"locked"`
	IsUserPresent       bool   `json:"is_user_present"`
	CenterDisplayState  int    `json:"center_display_state"`
	UpdateAvailable     bool   `json:"update_available"`
	
	// Doors and openings
	DriverFrontDoorOpen    bool `json:"driver_front_door_open"`
	DriverRearDoorOpen     bool `json:"driver_rear_door_open"`
	PassengerFrontDoorOpen bool `json:"passenger_front_door_open"`
	PassengerRearDoorOpen  bool `json:"passenger_rear_door_open"`
	DoorsOpen              bool `json:"doors_open"`
	FrunkOpen              bool `json:"frunk_open"`
	TrunkOpen              bool `json:"trunk_open"`
	WindowsOpen            bool `json:"windows_open"`
	
	// Metadata
	Since       string    `json:"since"`
	Timestamp   string    `json:"timestamp"`
	LastUpdated time.Time `json:"last_updated"`
}

// VehicleDataStore provides thread-safe access to vehicle data
type VehicleDataStore struct {
	data map[string]interface{}
	mu   sync.RWMutex
}

// NewVehicleDataStore creates a new vehicle data store
func NewVehicleDataStore() *VehicleDataStore {
	return &VehicleDataStore{
		data: make(map[string]interface{}),
	}
}

// UpdateField updates a specific field in the vehicle data
func (vds *VehicleDataStore) UpdateField(field string, value interface{}) {
	vds.mu.Lock()
	defer vds.mu.Unlock()
	vds.data[field] = value
	vds.data["last_updated"] = time.Now()
}

// GetVehicleData returns the current vehicle data as a VehicleData struct
func (vds *VehicleDataStore) GetVehicleData() *VehicleData {
	vds.mu.RLock()
	defer vds.mu.RUnlock()

	if len(vds.data) == 0 {
		return nil
	}

	vehicleData := &VehicleData{
		Timestamp: time.Now().Format("2006-01-02 15:04:05"),
	}

	if lastUpdated, ok := vds.data["last_updated"].(time.Time); ok {
		vehicleData.LastUpdated = lastUpdated
		vehicleData.Timestamp = lastUpdated.Format("2006-01-02 15:04:05")
	}

	// Basic vehicle info
	if val, ok := vds.data["display_name"].(string); ok {
		vehicleData.DisplayName = val
	}
	if val, ok := vds.data["model"].(string); ok {
		vehicleData.Model = val
	}
	if val, ok := vds.data["version"].(string); ok {
		vehicleData.Version = val
	}
	if val, ok := vds.data["trim_badging"].(string); ok {
		vehicleData.TrimBadging = val
	}
	if val, ok := vds.data["exterior_color"].(string); ok {
		vehicleData.ExteriorColor = val
	}
	if val, ok := vds.data["spoiler_type"].(string); ok {
		vehicleData.SpoilerType = val
	}
	if val, ok := vds.data["wheel_type"].(string); ok {
		vehicleData.WheelType = val
	}

	// Battery and charging
	if val, ok := vds.data["battery_level"].(int); ok {
		vehicleData.BatteryLevel = val
	}
	if val, ok := vds.data["usable_battery_level"].(int); ok {
		vehicleData.UsableBatteryLevel = val
	}
	if val, ok := vds.data["est_battery_range_km"].(float64); ok {
		vehicleData.EstRange = val
	}
	if val, ok := vds.data["ideal_battery_range_km"].(float64); ok {
		vehicleData.IdealBatteryRange = val
	}
	if val, ok := vds.data["rated_battery_range_km"].(float64); ok {
		vehicleData.RatedBatteryRange = val
	}
	if val, ok := vds.data["charging_state"].(string); ok {
		vehicleData.ChargeState = val
	}
	if val, ok := vds.data["charge_limit_soc"].(int); ok {
		vehicleData.ChargeLimitSoc = val
	}
	if val, ok := vds.data["charge_current_request"].(int); ok {
		vehicleData.ChargeCurrentReq = val
	}
	if val, ok := vds.data["charge_current_request_max"].(int); ok {
		vehicleData.ChargeCurrentReqMax = val
	}
	if val, ok := vds.data["charge_energy_added"].(float64); ok {
		vehicleData.ChargeEnergyAdded = val
	}
	if val, ok := vds.data["time_to_full_charge"].(float64); ok {
		vehicleData.TimeToFullCharge = val
	}
	if val, ok := vds.data["charger_actual_current"].(int); ok {
		vehicleData.ChargerActualCurrent = val
	}
	if val, ok := vds.data["charger_power"].(int); ok {
		vehicleData.ChargerPower = val
	}
	if val, ok := vds.data["charger_voltage"].(int); ok {
		vehicleData.ChargerVoltage = val
	}
	if val, ok := vds.data["plugged_in"].(bool); ok {
		vehicleData.PluggedIn = val
	}
	if val, ok := vds.data["charge_port_door_open"].(bool); ok {
		vehicleData.ChargePortDoorOpen = val
	}

	// Temperature and climate
	if val, ok := vds.data["inside_temp"].(float64); ok {
		vehicleData.InteriorTemp = val
	}
	if val, ok := vds.data["outside_temp"].(float64); ok {
		vehicleData.ExteriorTemp = val
	}
	if val, ok := vds.data["climate_keeper_mode"].(string); ok {
		vehicleData.ClimateKeeperMode = val
	}
	if val, ok := vds.data["is_climate_on"].(bool); ok {
		vehicleData.IsClimateOn = val
	}
	if val, ok := vds.data["is_preconditioning"].(bool); ok {
		vehicleData.IsPreconditioning = val
	}

	// TPMS
	if val, ok := vds.data["tpms_pressure_fl"].(float64); ok {
		vehicleData.TirePressureFL = val
	}
	if val, ok := vds.data["tpms_pressure_fr"].(float64); ok {
		vehicleData.TirePressureFR = val
	}
	if val, ok := vds.data["tpms_pressure_rl"].(float64); ok {
		vehicleData.TirePressureRL = val
	}
	if val, ok := vds.data["tpms_pressure_rr"].(float64); ok {
		vehicleData.TirePressureRR = val
	}
	if val, ok := vds.data["tpms_soft_warning_fl"].(bool); ok {
		vehicleData.TpmsSoftWarningFL = val
	}
	if val, ok := vds.data["tpms_soft_warning_fr"].(bool); ok {
		vehicleData.TpmsSoftWarningFR = val
	}
	if val, ok := vds.data["tpms_soft_warning_rl"].(bool); ok {
		vehicleData.TpmsSoftWarningRL = val
	}
	if val, ok := vds.data["tpms_soft_warning_rr"].(bool); ok {
		vehicleData.TpmsSoftWarningRR = val
	}

	// Location and movement
	if val, ok := vds.data["latitude"].(float64); ok {
		vehicleData.Latitude = val
	}
	if val, ok := vds.data["longitude"].(float64); ok {
		vehicleData.Longitude = val
	}
	if val, ok := vds.data["elevation"].(float64); ok {
		vehicleData.Elevation = val
	}
	if val, ok := vds.data["speed"].(float64); ok {
		vehicleData.Speed = val
	}
	if val, ok := vds.data["power"].(float64); ok {
		vehicleData.Power = val
	}
	if val, ok := vds.data["heading"].(int); ok {
		vehicleData.Heading = val
	}
	if val, ok := vds.data["shift_state"].(string); ok {
		vehicleData.ShiftState = val
	}
	if val, ok := vds.data["odometer"].(float64); ok {
		vehicleData.Odometer = val
	}

	// Vehicle state and security
	if val, ok := vds.data["state"].(string); ok {
		vehicleData.State = val
	}
	if val, ok := vds.data["healthy"].(bool); ok {
		vehicleData.Healthy = val
	}
	if val, ok := vds.data["locked"].(bool); ok {
		vehicleData.Locked = val
	}
	if val, ok := vds.data["is_user_present"].(bool); ok {
		vehicleData.IsUserPresent = val
	}
	if val, ok := vds.data["center_display_state"].(int); ok {
		vehicleData.CenterDisplayState = val
	}
	if val, ok := vds.data["update_available"].(bool); ok {
		vehicleData.UpdateAvailable = val
	}

	// Doors and openings
	if val, ok := vds.data["driver_front_door_open"].(bool); ok {
		vehicleData.DriverFrontDoorOpen = val
	}
	if val, ok := vds.data["driver_rear_door_open"].(bool); ok {
		vehicleData.DriverRearDoorOpen = val
	}
	if val, ok := vds.data["passenger_front_door_open"].(bool); ok {
		vehicleData.PassengerFrontDoorOpen = val
	}
	if val, ok := vds.data["passenger_rear_door_open"].(bool); ok {
		vehicleData.PassengerRearDoorOpen = val
	}
	if val, ok := vds.data["doors_open"].(bool); ok {
		vehicleData.DoorsOpen = val
	}
	if val, ok := vds.data["frunk_open"].(bool); ok {
		vehicleData.FrunkOpen = val
	}
	if val, ok := vds.data["trunk_open"].(bool); ok {
		vehicleData.TrunkOpen = val
	}
	if val, ok := vds.data["windows_open"].(bool); ok {
		vehicleData.WindowsOpen = val
	}

	// Metadata
	if val, ok := vds.data["since"].(string); ok {
		vehicleData.Since = val
	}

	return vehicleData
}

// GetOpeningsStatus returns a summary of open doors, windows, frunk, trunk
func (vd *VehicleData) GetOpeningsStatus() string {
	var openings []string
	
	if vd.DriverFrontDoorOpen {
		openings = append(openings, "Driver Front Door")
	}
	if vd.DriverRearDoorOpen {
		openings = append(openings, "Driver Rear Door")
	}
	if vd.PassengerFrontDoorOpen {
		openings = append(openings, "Passenger Front Door")
	}
	if vd.PassengerRearDoorOpen {
		openings = append(openings, "Passenger Rear Door")
	}
	if vd.FrunkOpen {
		openings = append(openings, "Frunk")
	}
	if vd.TrunkOpen {
		openings = append(openings, "Trunk")
	}
	if vd.WindowsOpen {
		openings = append(openings, "Windows")
	}
	if vd.ChargePortDoorOpen {
		openings = append(openings, "Charge Port")
	}
	
	if len(openings) == 0 {
		return "All closed"
	}
	
	return strings.Join(openings, ", ") + " open"
}

// GetSecurityStatus returns security-related status
func (vd *VehicleData) GetSecurityStatus() string {
	var status []string
	
	if !vd.Locked {
		status = append(status, "Unlocked")
	}
	if vd.IsUserPresent {
		status = append(status, "User present")
	}
	if !vd.Healthy {
		status = append(status, "Health issue")
	}
	if vd.UpdateAvailable {
		status = append(status, "Update available")
	}
	
	if len(status) == 0 {
		return "Secure"
	}
	
	return strings.Join(status, " • ")
}

// GetChargingInsights returns charging-related insights
func (vd *VehicleData) GetChargingInsights() string {
	if vd.ChargeState == "Disconnected" && !vd.PluggedIn {
		return ""
	}
	
	var insights []string
	
	if vd.PluggedIn && vd.ChargeState == "Disconnected" {
		insights = append(insights, "Plugged in but not charging")
	}
	
	if vd.ChargeState == "Charging" {
		if vd.ChargerPower > 0 {
			insights = append(insights, fmt.Sprintf("Charging at %dkW", vd.ChargerPower))
		}
		if vd.TimeToFullCharge > 0 {
			hours := int(vd.TimeToFullCharge)
			minutes := int((vd.TimeToFullCharge - float64(hours)) * 60)
			if hours > 0 {
				insights = append(insights, fmt.Sprintf("%dh %dm to full", hours, minutes))
			} else {
				insights = append(insights, fmt.Sprintf("%dm to full", minutes))
			}
		}
	}
	
	if len(insights) == 0 {
		return ""
	}
	
	return strings.Join(insights, " • ")
}