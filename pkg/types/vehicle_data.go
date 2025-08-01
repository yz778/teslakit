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
	DisplayName   string `json:"display_name"`
	Model         string `json:"model"`
	Version       string `json:"version"`
	TrimBadging   string `json:"trim_badging"`
	ExteriorColor string `json:"exterior_color"`
	SpoilerType   string `json:"spoiler_type"`
	WheelType     string `json:"wheel_type"`

	// Battery and charging
	BatteryLevel         int     `json:"battery_level"`
	UsableBatteryLevel   int     `json:"usable_battery_level"`
	EstRange             float64 `json:"est_battery_range_km"`
	IdealBatteryRange    float64 `json:"ideal_battery_range_km"`
	RatedBatteryRange    float64 `json:"rated_battery_range_km"`
	ChargeState          string  `json:"charging_state"`
	ChargeLimitSoc       int     `json:"charge_limit_soc"`
	ChargeCurrentReq     int     `json:"charge_current_request"`
	ChargeCurrentReqMax  int     `json:"charge_current_request_max"`
	ChargeEnergyAdded    float64 `json:"charge_energy_added"`
	TimeToFullCharge     float64 `json:"time_to_full_charge"`
	ChargerActualCurrent int     `json:"charger_actual_current"`
	ChargerPower         int     `json:"charger_power"`
	ChargerVoltage       int     `json:"charger_voltage"`
	PluggedIn            bool    `json:"plugged_in"`
	ChargePortDoorOpen   bool    `json:"charge_port_door_open"`

	// Temperature and climate
	InteriorTemp      float64 `json:"inside_temp"`
	ExteriorTemp      float64 `json:"outside_temp"`
	ClimateKeeperMode string  `json:"climate_keeper_mode"`
	IsClimateOn       bool    `json:"is_climate_on"`
	IsPreconditioning bool    `json:"is_preconditioning"`

	// TPMS
	TirePressureFL    float64 `json:"tpms_pressure_fl"`
	TirePressureFR    float64 `json:"tpms_pressure_fr"`
	TirePressureRL    float64 `json:"tpms_pressure_rl"`
	TirePressureRR    float64 `json:"tpms_pressure_rr"`
	TpmsSoftWarningFL bool    `json:"tpms_soft_warning_fl"`
	TpmsSoftWarningFR bool    `json:"tpms_soft_warning_fr"`
	TpmsSoftWarningRL bool    `json:"tpms_soft_warning_rl"`
	TpmsSoftWarningRR bool    `json:"tpms_soft_warning_rr"`

	// Location and movement
	Latitude   float64 `json:"latitude"`
	Longitude  float64 `json:"longitude"`
	Elevation  float64 `json:"elevation"`
	Speed      float64 `json:"speed"`
	Power      float64 `json:"power"`
	Heading    int     `json:"heading"`
	ShiftState string  `json:"shift_state"`
	Odometer   float64 `json:"odometer"`

	// Vehicle state and security
	State              string `json:"state"`
	Healthy            bool   `json:"healthy"`
	Locked             bool   `json:"locked"`
	IsUserPresent      bool   `json:"is_user_present"`
	CenterDisplayState int    `json:"center_display_state"`
	UpdateAvailable    bool   `json:"update_available"`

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
	data *VehicleData
	mu   sync.RWMutex
}

// NewVehicleDataStore creates a new vehicle data store
func NewVehicleDataStore() *VehicleDataStore {
	return &VehicleDataStore{
		data: &VehicleData{},
	}
}

// UpdateField updates a specific field in the vehicle data
func (vds *VehicleDataStore) UpdateField(field string, value interface{}) {
	vds.mu.Lock()
	defer vds.mu.Unlock()

	// Update the last updated timestamp
	vds.data.LastUpdated = time.Now()
	vds.data.Timestamp = vds.data.LastUpdated.Format("2006-01-02 15:04:05")

	// Update the specific field based on field name
	switch field {
	// Basic vehicle info
	case "display_name":
		if v, ok := value.(string); ok {
			vds.data.DisplayName = v
		}
	case "model":
		if v, ok := value.(string); ok {
			vds.data.Model = v
		}
	case "version":
		if v, ok := value.(string); ok {
			vds.data.Version = v
		}
	case "trim_badging":
		if v, ok := value.(string); ok {
			vds.data.TrimBadging = v
		}
	case "exterior_color":
		if v, ok := value.(string); ok {
			vds.data.ExteriorColor = v
		}
	case "spoiler_type":
		if v, ok := value.(string); ok {
			vds.data.SpoilerType = v
		}
	case "wheel_type":
		if v, ok := value.(string); ok {
			vds.data.WheelType = v
		}

	// Battery and charging
	case "battery_level":
		if v, ok := value.(int); ok {
			vds.data.BatteryLevel = v
		}
	case "usable_battery_level":
		if v, ok := value.(int); ok {
			vds.data.UsableBatteryLevel = v
		}
	case "est_battery_range_km":
		if v, ok := value.(float64); ok {
			vds.data.EstRange = v
		}
	case "ideal_battery_range_km":
		if v, ok := value.(float64); ok {
			vds.data.IdealBatteryRange = v
		}
	case "rated_battery_range_km":
		if v, ok := value.(float64); ok {
			vds.data.RatedBatteryRange = v
		}
	case "charging_state":
		if v, ok := value.(string); ok {
			vds.data.ChargeState = v
		}
	case "charge_limit_soc":
		if v, ok := value.(int); ok {
			vds.data.ChargeLimitSoc = v
		}
	case "charge_current_request":
		if v, ok := value.(int); ok {
			vds.data.ChargeCurrentReq = v
		}
	case "charge_current_request_max":
		if v, ok := value.(int); ok {
			vds.data.ChargeCurrentReqMax = v
		}
	case "charge_energy_added":
		if v, ok := value.(float64); ok {
			vds.data.ChargeEnergyAdded = v
		}
	case "time_to_full_charge":
		if v, ok := value.(float64); ok {
			vds.data.TimeToFullCharge = v
		}
	case "charger_actual_current":
		if v, ok := value.(int); ok {
			vds.data.ChargerActualCurrent = v
		}
	case "charger_power":
		if v, ok := value.(int); ok {
			vds.data.ChargerPower = v
		}
	case "charger_voltage":
		if v, ok := value.(int); ok {
			vds.data.ChargerVoltage = v
		}
	case "plugged_in":
		if v, ok := value.(bool); ok {
			vds.data.PluggedIn = v
		}
	case "charge_port_door_open":
		if v, ok := value.(bool); ok {
			vds.data.ChargePortDoorOpen = v
		}

	// Temperature and climate
	case "inside_temp":
		if v, ok := value.(float64); ok {
			vds.data.InteriorTemp = v
		}
	case "outside_temp":
		if v, ok := value.(float64); ok {
			vds.data.ExteriorTemp = v
		}
	case "climate_keeper_mode":
		if v, ok := value.(string); ok {
			vds.data.ClimateKeeperMode = v
		}
	case "is_climate_on":
		if v, ok := value.(bool); ok {
			vds.data.IsClimateOn = v
		}
	case "is_preconditioning":
		if v, ok := value.(bool); ok {
			vds.data.IsPreconditioning = v
		}

	// TPMS
	case "tpms_pressure_fl":
		if v, ok := value.(float64); ok {
			vds.data.TirePressureFL = v
		}
	case "tpms_pressure_fr":
		if v, ok := value.(float64); ok {
			vds.data.TirePressureFR = v
		}
	case "tpms_pressure_rl":
		if v, ok := value.(float64); ok {
			vds.data.TirePressureRL = v
		}
	case "tpms_pressure_rr":
		if v, ok := value.(float64); ok {
			vds.data.TirePressureRR = v
		}
	case "tpms_soft_warning_fl":
		if v, ok := value.(bool); ok {
			vds.data.TpmsSoftWarningFL = v
		}
	case "tpms_soft_warning_fr":
		if v, ok := value.(bool); ok {
			vds.data.TpmsSoftWarningFR = v
		}
	case "tpms_soft_warning_rl":
		if v, ok := value.(bool); ok {
			vds.data.TpmsSoftWarningRL = v
		}
	case "tpms_soft_warning_rr":
		if v, ok := value.(bool); ok {
			vds.data.TpmsSoftWarningRR = v
		}

	// Location and movement
	case "latitude":
		if v, ok := value.(float64); ok {
			vds.data.Latitude = v
		}
	case "longitude":
		if v, ok := value.(float64); ok {
			vds.data.Longitude = v
		}
	case "elevation":
		if v, ok := value.(float64); ok {
			vds.data.Elevation = v
		}
	case "speed":
		if v, ok := value.(float64); ok {
			vds.data.Speed = v
		}
	case "power":
		if v, ok := value.(float64); ok {
			vds.data.Power = v
		}
	case "heading":
		if v, ok := value.(int); ok {
			vds.data.Heading = v
		}
	case "shift_state":
		if v, ok := value.(string); ok {
			vds.data.ShiftState = v
		}
	case "odometer":
		if v, ok := value.(float64); ok {
			vds.data.Odometer = v
		}

	// Vehicle state and security
	case "state":
		if v, ok := value.(string); ok {
			vds.data.State = v
		}
	case "healthy":
		if v, ok := value.(bool); ok {
			vds.data.Healthy = v
		}
	case "locked":
		if v, ok := value.(bool); ok {
			vds.data.Locked = v
		}
	case "is_user_present":
		if v, ok := value.(bool); ok {
			vds.data.IsUserPresent = v
		}
	case "center_display_state":
		if v, ok := value.(int); ok {
			vds.data.CenterDisplayState = v
		}
	case "update_available":
		if v, ok := value.(bool); ok {
			vds.data.UpdateAvailable = v
		}

	// Doors and openings
	case "driver_front_door_open":
		if v, ok := value.(bool); ok {
			vds.data.DriverFrontDoorOpen = v
		}
	case "driver_rear_door_open":
		if v, ok := value.(bool); ok {
			vds.data.DriverRearDoorOpen = v
		}
	case "passenger_front_door_open":
		if v, ok := value.(bool); ok {
			vds.data.PassengerFrontDoorOpen = v
		}
	case "passenger_rear_door_open":
		if v, ok := value.(bool); ok {
			vds.data.PassengerRearDoorOpen = v
		}
	case "doors_open":
		if v, ok := value.(bool); ok {
			vds.data.DoorsOpen = v
		}
	case "frunk_open":
		if v, ok := value.(bool); ok {
			vds.data.FrunkOpen = v
		}
	case "trunk_open":
		if v, ok := value.(bool); ok {
			vds.data.TrunkOpen = v
		}
	case "windows_open":
		if v, ok := value.(bool); ok {
			vds.data.WindowsOpen = v
		}

	// Metadata
	case "since":
		if v, ok := value.(string); ok {
			vds.data.Since = v
		}
	}
}

// GetVehicleData returns the current vehicle data as a VehicleData struct
func (vds *VehicleDataStore) GetVehicleData() *VehicleData {
	vds.mu.RLock()
	defer vds.mu.RUnlock()

	if vds.data == nil {
		return nil
	}

	// Return a copy of the data to avoid race conditions
	dataCopy := *vds.data
	return &dataCopy
}

func (vds *VehicleDataStore) SetVehicleData(data *VehicleData) {
	vds.mu.Lock()
	defer vds.mu.Unlock()
	vds.data = data
}

// UpdateVehicleData updates the entire vehicle data struct
func (vds *VehicleDataStore) UpdateVehicleData(data *VehicleData) {
	vds.mu.Lock()
	defer vds.mu.Unlock()
	*vds.data = *data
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
