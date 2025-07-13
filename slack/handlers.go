package slack

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"teslakit/pkg/types"
	"time"
)

// TeslaDataHandler handles Tesla-specific data requests and formatting
type TeslaDataHandler struct {
	config            *types.Config
	app               *SlackApp
	latestVehicleData *VehicleData // Cache for latest vehicle data
}

// NewTeslaDataHandler creates a new Tesla data handler
func NewTeslaDataHandler(config *types.Config, app *SlackApp) *TeslaDataHandler {
	return &TeslaDataHandler{
		config:            config,
		app:               app,
		latestVehicleData: nil,
	}
}

// VehicleData represents Tesla vehicle data structure
type VehicleData struct {
	BatteryLevel   int     `json:"battery_level"`
	EstRange       float64 `json:"est_battery_range"`
	ChargeState    string  `json:"charging_state"`
	InteriorTemp   float64 `json:"inside_temp"`
	ExteriorTemp   float64 `json:"outside_temp"`
	TirePressureFL float64 `json:"tpms_pressure_fl"`
	TirePressureFR float64 `json:"tpms_pressure_fr"`
	TirePressureRL float64 `json:"tpms_pressure_rl"`
	TirePressureRR float64 `json:"tpms_pressure_rr"`
	Latitude       float64 `json:"latitude"`
	Longitude      float64 `json:"longitude"`
	Speed          float64 `json:"speed"`
	Power          float64 `json:"power"`
	ShiftState     string  `json:"shift_state"`
	Timestamp      string  `json:"timestamp"`
}

// GeoapifyResponse represents the response from Geoapify reverse geocoding API
type GeoapifyResponse struct {
	Features []struct {
		Properties struct {
			Formatted    string `json:"formatted"`
			AddressLine1 string `json:"address_line1"`
			AddressLine2 string `json:"address_line2"`
			City         string `json:"city"`
			State        string `json:"state"`
			Country      string `json:"country"`
			Postcode     string `json:"postcode"`
		} `json:"properties"`
	} `json:"features"`
}

// FormatVehicleStatus formats vehicle data for Slack display
func (h *TeslaDataHandler) FormatVehicleStatus(data *VehicleData) string {
	if data == nil {
		return "❌ No vehicle data available"
	}

	// Battery status emoji
	batteryEmoji := "🔋"
	if data.BatteryLevel <= 20 {
		batteryEmoji = "🪫"
	} else if data.BatteryLevel >= 80 {
		batteryEmoji = "🔋"
	}

	// Charging status
	chargingStatus := "Not charging"
	if data.ChargeState == "Charging" {
		chargingStatus = "⚡ Charging"
	} else if data.ChargeState == "Complete" {
		chargingStatus = "✅ Charge complete"
	}

	// Temperature status
	tempEmoji := "🌡️"
	if data.InteriorTemp > 30 {
		tempEmoji = "🔥"
	} else if data.InteriorTemp < 10 {
		tempEmoji = "🧊"
	}

	// Vehicle state
	vehicleState := "Parked"
	if data.ShiftState != "" && data.ShiftState != "P" {
		vehicleState = fmt.Sprintf("Driving (%s)", data.ShiftState)
	}
	if data.Speed > 0 {
		vehicleState = fmt.Sprintf("Driving (%.1f km/h)", data.Speed)
	}

	// Get location information
	var locationInfo string
	if data.Latitude != 0 && data.Longitude != 0 {
		location := h.getReverseGeo(data.Latitude, data.Longitude)
		locationInfo = fmt.Sprintf("\n📍 *Location:* %s", location)
	}

	return fmt.Sprintf(`🚗 *Tesla Vehicle Status*

%s *Battery:* %d%% (%.1f km range)
⚡ *Charging:* %s

%s *Temperature:*
   • Interior: %.1f°C
   • Exterior: %.1f°C

🚗 *Vehicle State:* %s%s

🛞 *Tire Pressure:*
   • Front Left: %.2f bar
   • Front Right: %.2f bar
   • Rear Left: %.2f bar
   • Rear Right: %.2f bar

🕐 *Last Updated:* %s`,
		batteryEmoji, data.BatteryLevel, data.EstRange,
		chargingStatus,
		tempEmoji,
		data.InteriorTemp, data.ExteriorTemp,
		vehicleState, locationInfo,
		data.TirePressureFL, data.TirePressureFR,
		data.TirePressureRL, data.TirePressureRR,
		h.formatTimestamp(data.Timestamp))
}

// FormatAlert formats alert messages for Slack
func (h *TeslaDataHandler) FormatAlert(alertType, message string) string {
	var emoji string
	var title string

	switch strings.ToLower(alertType) {
	case "range", "battery":
		emoji = "🪫"
		title = "Low Battery Alert"
	case "temperature", "temp":
		emoji = "🔥"
		title = "Temperature Alert"
	case "tpms", "tire", "pressure":
		emoji = "🛞"
		title = "Tire Pressure Alert"
	default:
		emoji = "⚠️"
		title = "Vehicle Alert"
	}

	return fmt.Sprintf("%s *%s*\n\n%s\n\n_Time: %s_",
		emoji, title, message, time.Now().Format("2006-01-02 15:04:05"))
}

// ParseMQTTData parses MQTT payload data into VehicleData struct
func (h *TeslaDataHandler) ParseMQTTData(topic, payload string) *VehicleData {
	// This is a simplified parser - you'd need to implement based on your actual MQTT data structure
	data := &VehicleData{
		Timestamp: time.Now().Format("2006-01-02 15:04:05"),
	}

	// Parse different MQTT topics
	topicParts := strings.Split(topic, "/")
	if len(topicParts) < 3 {
		return nil
	}

	// Extract the data field from topic (e.g., teslamate/cars/1/battery_level)
	if len(topicParts) >= 4 {
		field := topicParts[3]

		switch field {
		case "battery_level":
			if val, err := strconv.Atoi(payload); err == nil {
				data.BatteryLevel = val
			}
		case "est_battery_range":
			if val, err := strconv.ParseFloat(payload, 64); err == nil {
				data.EstRange = val
			}
		case "charging_state":
			data.ChargeState = payload
		case "inside_temp":
			if val, err := strconv.ParseFloat(payload, 64); err == nil {
				data.InteriorTemp = val
			}
		case "outside_temp":
			if val, err := strconv.ParseFloat(payload, 64); err == nil {
				data.ExteriorTemp = val
			}
		case "tpms_pressure_fl":
			if val, err := strconv.ParseFloat(payload, 64); err == nil {
				data.TirePressureFL = val
			}
		case "tpms_pressure_fr":
			if val, err := strconv.ParseFloat(payload, 64); err == nil {
				data.TirePressureFR = val
			}
		case "tpms_pressure_rl":
			if val, err := strconv.ParseFloat(payload, 64); err == nil {
				data.TirePressureRL = val
			}
		case "tpms_pressure_rr":
			if val, err := strconv.ParseFloat(payload, 64); err == nil {
				data.TirePressureRR = val
			}
		case "latitude":
			if val, err := strconv.ParseFloat(payload, 64); err == nil {
				data.Latitude = val
			}
		case "longitude":
			if val, err := strconv.ParseFloat(payload, 64); err == nil {
				data.Longitude = val
			}
		case "speed":
			if val, err := strconv.ParseFloat(payload, 64); err == nil {
				data.Speed = val
			}
		case "power":
			if val, err := strconv.ParseFloat(payload, 64); err == nil {
				data.Power = val
			}
		case "shift_state":
			data.ShiftState = payload
		}
	}

	// Update the cached vehicle data with the new information
	h.UpdateVehicleData(data)

	return data
}

// formatTimestamp formats timestamp for display
func (h *TeslaDataHandler) formatTimestamp(timestamp string) string {
	if timestamp == "" {
		return "Unknown"
	}

	// Try to parse and reformat timestamp
	if t, err := time.Parse("2006-01-02 15:04:05", timestamp); err == nil {
		return t.Format("Jan 2, 2006 at 3:04 PM")
	}

	return timestamp
}

// getReverseGeo performs reverse geocoding using Geoapify API
func (h *TeslaDataHandler) getReverseGeo(lat, lon float64) string {
	if h.config.Geoapify.APIKey == "" {
		return fmt.Sprintf("%.6f, %.6f", lat, lon)
	}

	url := fmt.Sprintf("https://api.geoapify.com/v1/geocode/reverse?lat=%f&lon=%f&apiKey=%s",
		lat, lon, h.config.Geoapify.APIKey)

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		log.Printf("Error fetching reverse geocoding: %v", err)
		return fmt.Sprintf("%.6f, %.6f", lat, lon)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Printf("Reverse geocoding API returned status: %d", resp.StatusCode)
		return fmt.Sprintf("%.6f, %.6f", lat, lon)
	}

	var result GeoapifyResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		log.Printf("Error decoding reverse geocoding response: %v", err)
		return fmt.Sprintf("%.6f, %.6f", lat, lon)
	}

	if len(result.Features) > 0 && result.Features[0].Properties.Formatted != "" {
		return result.Features[0].Properties.Formatted
	}

	return fmt.Sprintf("%.6f, %.6f", lat, lon)
}

// UpdateVehicleData updates the cached vehicle data
func (h *TeslaDataHandler) UpdateVehicleData(data *VehicleData) {
	h.latestVehicleData = data
}

// GetLatestVehicleData returns the latest cached vehicle data
func (h *TeslaDataHandler) GetLatestVehicleData() *VehicleData {
	return h.latestVehicleData
}

// GetVehicleStatusCommand handles the /tesla command with blocks
func (h *TeslaDataHandler) GetVehicleStatusCommand() string {
	// Try to get the latest vehicle data first
	latestData := h.GetLatestVehicleData()

	// If we have vehicle data, use FormatVehicleStatus
	if latestData != nil {
		return h.FormatVehicleStatus(latestData)
	}

	// Fallback: Show informational message when no data is available
	return fmt.Sprintf(`🚗 *Tesla Vehicle Status*

❌ No vehicle data available

_To get real-time vehicle data, ensure your TeslaMate instance is running and publishing MQTT data._

*Monitoring Capabilities:*
• Battery level and range
• Charging status
• Interior/exterior temperature
• Tire pressure (TPMS)
• Vehicle location and speed

*Available Commands:*
• `+"`tesla`"+` - Show current vehicle status
• `+"`tesla alerts`"+` - Show recent alerts
• `+"`tesla config`"+` - Show monitoring configuration

*Real-time Alerts:*
The bot automatically monitors your vehicle and sends alerts for:
• Low battery (< %d km range)
• High interior temperature (> %d°C)
• Low tire pressure (< %.2f bar)

_Configure alert channels with SLACK_ALERT_CHANNEL environment variable._`,
		h.config.Alerts.Range.ThresholdKm,
		h.config.Alerts.InteriorTemp.ThresholdC,
		h.config.Alerts.TPMS.LowPressureBar)
}

// HandleTeslaSubcommand handles subcommands for /tesla
func (h *TeslaDataHandler) HandleTeslaSubcommand(subcommand string) string {
	switch strings.ToLower(strings.TrimSpace(subcommand)) {
	case "alerts":
		return h.getRecentAlerts()
	case "config", "configuration":
		return h.getMonitoringConfig()
	case "help":
		return h.getTeslaHelp()
	default:
		return h.GetVehicleStatusCommand()
	}
}

// getRecentAlerts returns recent alert information
func (h *TeslaDataHandler) getRecentAlerts() string {
	return fmt.Sprintf(`📊 *Recent Tesla Alerts*

_Alert history would be displayed here in a full implementation._

*Alert Types Monitored:*
🪫 Low battery alerts
🔥 Temperature alerts
🛞 Tire pressure alerts

*Current Thresholds:*
• Range: < %d km
• Interior temp: > %d°C
• Tire pressure: < %.2f bar

Use `+"`tesla config`"+` to see detailed monitoring configuration.`,
		h.config.Alerts.Range.ThresholdKm,
		h.config.Alerts.InteriorTemp.ThresholdC,
		h.config.Alerts.TPMS.LowPressureBar)
}

// getMonitoringConfig returns current monitoring configuration
func (h *TeslaDataHandler) getMonitoringConfig() string {
	return fmt.Sprintf(`⚙️ *Tesla Monitoring Configuration*

*Range Monitoring:*
• Threshold: %d km
• Alert increment: %d km

*Temperature Monitoring:*
• Threshold: %d°C
• Alert increment: %d°C

*TPMS Monitoring:*
• Low pressure threshold: %.2f bar
• Deviation threshold: %.2f bar

*MQTT Configuration:*
• Broker: %s
• Topic: %s

*Notifications:*
• Slack alerts: %s
• Email alerts: %s`,
		h.config.Alerts.Range.ThresholdKm,
		h.config.Alerts.Range.Increment,
		h.config.Alerts.InteriorTemp.ThresholdC,
		h.config.Alerts.InteriorTemp.Increment,
		h.config.Alerts.TPMS.LowPressureBar,
		h.config.Alerts.TPMS.DeviationBar,
		h.maskSensitiveURL(h.config.MQTT.BrokerURL),
		h.config.MQTT.Topic,
		h.getEnabledStatus(h.config.Slack.WebhookURL != ""),
		h.getEnabledStatus(h.config.Email.SMTPHost != ""))
}

// getTeslaHelp returns help for Tesla commands
func (h *TeslaDataHandler) getTeslaHelp() string {
	return `🚗 *Tesla Command Help*

*Usage:*
• ` + "`tesla`" + ` - Show current vehicle status
• ` + "`tesla alerts`" + ` - Show recent alerts
• ` + "`tesla config`" + ` - Show monitoring configuration
• ` + "`tesla help`" + ` - Show this help message

*Features:*
• Real-time vehicle monitoring via TeslaMate
• Automatic alerts for low battery, high temperature, and tire pressure issues
• Integration with MQTT for live data
• Email and Slack notifications

*Setup:*
Make sure your TeslaMate instance is running and publishing to the configured MQTT topic.`
}

// Helper functions
func (h *TeslaDataHandler) maskSensitiveURL(url string) string {
	if url == "" {
		return "Not configured"
	}
	// Mask sensitive parts of URL
	if strings.Contains(url, "@") {
		parts := strings.Split(url, "@")
		if len(parts) == 2 {
			return "***@" + parts[1]
		}
	}
	return url
}

func (h *TeslaDataHandler) getEnabledStatus(enabled bool) string {
	if enabled {
		return "✅ Enabled"
	}
	return "❌ Disabled"
}
