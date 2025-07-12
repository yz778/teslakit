package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"net/smtp"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/google/uuid"
	"github.com/joho/godotenv"
)

// Config holds all application settings.
type Config struct {
	MQTT struct {
		BrokerURL string
		ClientID  string
		Topic     string
		Username  string
		Password  string
	}
	Slack struct {
		WebhookURL string
	}
	Email struct {
		SMTPHost     string
		SMTPPort     int
		SMTPUsername string
		SMTPPassword string
		From         string
		To           string
	}
	Alerts struct {
		Range struct {
			ThresholdKm int
			Increment   int
		}
		InteriorTemp struct {
			ThresholdC int
			Increment  int
		}
		TPMS struct {
			LowPressureBar float64
			DeviationBar   float64
		}
	}
}

type State struct {
	mu          sync.Mutex
	LastAlerted struct {
		Range      *float64
		InsideTemp *float64
	}
	TPMSData map[string]string
}

var (
	config Config
	state  State
)

func init() {
	if err := godotenv.Load(); err == nil {
		log.Println("Loading .env file")
	}

	config.MQTT.BrokerURL = getEnvAsString("MQTT_BROKER_URL", "")
	config.MQTT.ClientID = uuid.New().String()
	config.MQTT.Topic = getEnvAsString("MQTT_TOPIC", "teslamate/cars/1")
	config.MQTT.Username = getEnvAsString("MQTT_USERNAME", "")
	config.MQTT.Password = getEnvAsString("MQTT_PASSWORD", "")
	config.Slack.WebhookURL = getEnvAsString("SLACK_WEBHOOK_URL", "")
	config.Email.SMTPPort = getEnvAsInt("EMAIL_SMTP_PORT", 587)
	config.Email.SMTPUsername = getEnvAsString("EMAIL_SMTP_USERNAME", "")
	config.Email.SMTPPassword = getEnvAsString("EMAIL_SMTP_PASSWORD", "")
	config.Email.SMTPHost = getEnvAsString("EMAIL_SMTP_HOST", "")
	config.Email.From = getEnvAsString("EMAIL_FROM", "")
	config.Email.To = getEnvAsString("EMAIL_TO", "")
	config.Alerts.Range.ThresholdKm = getEnvAsInt("ALERT_RANGE_THRESHOLD_KM", 100)
	config.Alerts.Range.Increment = getEnvAsInt("ALERT_RANGE_INCREMENT", 10)
	config.Alerts.InteriorTemp.ThresholdC = getEnvAsInt("ALERT_INTERIOR_TEMP_THRESHOLD_C", 35)
	config.Alerts.InteriorTemp.Increment = getEnvAsInt("ALERT_INTERIOR_TEMP_INCREMENT", 2)
	config.Alerts.TPMS.LowPressureBar = getEnvAsFloat("ALERT_TPMS_LOW_PRESSURE_BAR", 2.75)
	config.Alerts.TPMS.DeviationBar = getEnvAsFloat("ALERT_TPMS_DEVIATION_BAR", 0.2)

	// Initialize state
	state.TPMSData = make(map[string]string)
	resetState()

	// Register handlers
	HANDLERS = []HandlerFunc{
		checkLowRange,
		checkInteriorTemp,
		checkTpms,
	}
}

func getEnvAsString(key string, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if valueStr := os.Getenv(key); valueStr != "" {
		if value, err := strconv.Atoi(valueStr); err == nil {
			return value
		}
	}
	return defaultValue
}

func getEnvAsFloat(key string, defaultValue float64) float64 {
	if valueStr := os.Getenv(key); valueStr != "" {
		if value, err := strconv.ParseFloat(valueStr, 64); err == nil {
			return value
		}
	}
	return defaultValue
}

// resetState resets the in-memory state.
func resetState() {
	state.mu.Lock()
	defer state.mu.Unlock()
	state.LastAlerted.Range = nil
	state.LastAlerted.InsideTemp = nil
	state.TPMSData = make(map[string]string) // Clear TPMS data
}

// sendSlackAlert sends a message to Slack.
func sendSlackAlert(message string) {
	log.Printf("Sending alert: %s", message)

	if config.Slack.WebhookURL == "" {
		log.Println("Slack webhook URL is not configured. Skipping Slack alert.")
		return
	}

	payload := map[string]string{"text": message}
	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		log.Printf("Failed to marshal Slack payload: %v", err)
		return
	}

	req, err := http.NewRequest("POST", config.Slack.WebhookURL, bytes.NewBuffer(jsonPayload))
	if err != nil {
		log.Printf("Failed to create Slack request: %v", err)
		return
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("Failed to send Slack alert: %v", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		log.Printf("Error sending Slack alert: %s %s, Response: %s", resp.Status, resp.Status, string(bodyBytes))
	}
}

// sendEmailAlert sends an email alert.
func sendEmailAlert(subject, message string) {
	if config.Email.SMTPHost == "" || config.Email.From == "" || config.Email.To == "" {
		log.Println("Email configuration is incomplete. Skipping email alert.")
		return
	}

	log.Printf("Sending email alert: %s", subject)

	// Compose email
	body := fmt.Sprintf(
		"From: %s\r\n"+
			"To: %s\r\n"+
			"Subject: %s\r\n\r\n%s",
		config.Email.From,
		config.Email.To,
		subject,
		message)

	// SMTP authentication
	var auth smtp.Auth
	if config.Email.SMTPUsername != "" && config.Email.SMTPPassword != "" {
		auth = smtp.PlainAuth("", config.Email.SMTPUsername, config.Email.SMTPPassword, config.Email.SMTPHost)
	}

	// Send email
	err := smtp.SendMail(
		fmt.Sprintf("%s:%d", config.Email.SMTPHost, config.Email.SMTPPort),
		auth,
		config.Email.From,
		[]string{config.Email.To},
		[]byte(body),
	)

	if err != nil {
		log.Printf("Failed to send email alert: %v", err)
	} else {
		log.Println("Email alert sent successfully")
	}
}

// HandlerFunc defines the signature for MQTT message handlers.
type HandlerFunc func(topic string, payload string)

// HANDLERS is a slice of all alert functions.
var HANDLERS []HandlerFunc

func checkLowRange(topic string, payload string) {
	if topic != config.MQTT.Topic+"/"+"/est_battery_range_km" {
		return
	}

	currentRange, err := strconv.ParseFloat(payload, 64)
	if err != nil {
		log.Printf("Failed to parse current range: %v", err)
		return
	}

	thresholdKm := float64(config.Alerts.Range.ThresholdKm)
	increment := float64(config.Alerts.Range.Increment)

	state.mu.Lock()
	defer state.mu.Unlock()

	if currentRange < thresholdKm &&
		(state.LastAlerted.Range == nil || *state.LastAlerted.Range-currentRange >= increment) {

		state.LastAlerted.Range = &currentRange
		currentAlertFunc(fmt.Sprintf("Model X Low Range 🪫 %.2f KM", currentRange))
	}
}

// checkInteriorTemp checks for high interior temperature.
func checkInteriorTemp(topic string, payload string) {
	if topic != config.MQTT.Topic+"/"+"/inside_temp" {
		return
	}

	currentTemp, err := strconv.ParseFloat(payload, 64)
	if err != nil {
		log.Printf("Failed to parse current interior temperature: %v", err)
		return
	}

	thresholdC := float64(config.Alerts.InteriorTemp.ThresholdC)
	increment := float64(config.Alerts.InteriorTemp.Increment)

	state.mu.Lock()
	defer state.mu.Unlock()

	if currentTemp > thresholdC &&
		(state.LastAlerted.InsideTemp == nil || currentTemp-*state.LastAlerted.InsideTemp >= increment) {

		state.LastAlerted.InsideTemp = &currentTemp
		currentAlertFunc(fmt.Sprintf("Model X Interior Temperature 🤒 %.2f C", currentTemp))
	}
}

// checkTpms checks for low tire pressure and significant deviation.
func checkTpms(topic string, payload string) {
	TPMS_TOPICS := []string{
		config.MQTT.Topic + "/" + "/tpms_soft_warning_fl",
		config.MQTT.Topic + "/" + "/tpms_soft_warning_rl",
		config.MQTT.Topic + "/" + "/tpms_soft_warning_fr",
		config.MQTT.Topic + "/" + "/tpms_soft_warning_rr",
		config.MQTT.Topic + "/" + "/tpms_pressure_fl",
		config.MQTT.Topic + "/" + "/tpms_pressure_rl",
		config.MQTT.Topic + "/" + "/tpms_pressure_fr",
		config.MQTT.Topic + "/" + "/tpms_pressure_rr",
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

	state.mu.Lock()
	defer state.mu.Unlock()

	state.TPMSData[topic] = payload

	hasAllData := true
	for _, t := range TPMS_TOPICS {
		if state.TPMSData[t] == "" {
			hasAllData = false
			break
		}
	}

	if !hasAllData {
		return
	}

	pressures := make(map[string]float64)
	var parseErr error
	pressures["fl"], parseErr = strconv.ParseFloat(state.TPMSData[config.MQTT.Topic+"/"+"/tpms_pressure_fl"], 64)
	if parseErr != nil {
		log.Printf("Error parsing TPMS FL pressure: %v", parseErr)
		return
	}
	pressures["fr"], parseErr = strconv.ParseFloat(state.TPMSData[config.MQTT.Topic+"/"+"/tpms_pressure_fr"], 64)
	if parseErr != nil {
		log.Printf("Error parsing TPMS FR pressure: %v", parseErr)
		return
	}
	pressures["rl"], parseErr = strconv.ParseFloat(state.TPMSData[config.MQTT.Topic+"/"+"/tpms_pressure_rl"], 64)
	if parseErr != nil {
		log.Printf("Error parsing TPMS RL pressure: %v", parseErr)
		return
	}
	pressures["rr"], parseErr = strconv.ParseFloat(state.TPMSData[config.MQTT.Topic+"/"+"/tpms_pressure_rr"], 64)
	if parseErr != nil {
		log.Printf("Error parsing TPMS RR pressure: %v", parseErr)
		return
	}

	tireNames := map[string]string{"fl": "Front Left", "fr": "Front Right", "rl": "Rear Left", "rr": "Rear Right"}

	var alertReasons []string

	// Check 1: Absolute Low Pressure
	for tire, pressure := range pressures {
		if pressure < config.Alerts.TPMS.LowPressureBar {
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
		if math.Abs(pressure-avg) > config.Alerts.TPMS.DeviationBar {
			alertReasons = append(alertReasons, fmt.Sprintf("Pressure Deviation: %s (%.2f BAR) vs avg (%.2f BAR).", tireNames[tire], pressure, avg))
		}
	}

	if len(alertReasons) > 0 {
		currentAlertFunc(fmt.Sprintf("Model X TPMS Alert ⚠️\n- %s", strings.Join(alertReasons, "\n- ")))
		resetState()
	}
}

func main() {
	log.Printf("Connecting to %s as %s", config.MQTT.BrokerURL, config.MQTT.ClientID)
	opts := mqtt.NewClientOptions().AddBroker(config.MQTT.BrokerURL).SetClientID(config.MQTT.ClientID)
	opts.SetUsername(config.MQTT.Username)
	opts.SetPassword(config.MQTT.Password)

	var client mqtt.Client
	for {
		client = mqtt.NewClient(opts)
		token := client.Connect()
		if token.Wait() && token.Error() == nil {
			log.Printf("Connected to MQTT broker")
			break
		}
		log.Printf("Failed to connect: %v. Retrying in 5 seconds...", token.Error())
		time.Sleep(5 * time.Second)
	}

	if token := client.Subscribe(config.MQTT.Topic+"/#", 0, func(client mqtt.Client, msg mqtt.Message) {
		log.Printf("MQTT message received: Topic=%s, Payload=%s", msg.Topic(), string(msg.Payload()))
		handleMqttMessage(msg.Topic(), string(msg.Payload()))
	}); token.Wait() && token.Error() != nil {
		log.Fatalf("Failed to subscribe to topic %s: %v", config.MQTT.Topic, token.Error())
	}

	log.Printf("Subscribed to topic: %s", config.MQTT.Topic)

	// Setup signal channel to listen for termination signals
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)

	// Wait for signal - this blocks the main goroutine
	sig := <-sigs
	log.Printf("Received signal %s, disconnecting MQTT client...", sig)
	client.Disconnect(250) // Wait 250ms for pending work
	log.Printf("MQTT client disconnected, exiting...")
}

// handleMqttMessage processes incoming MQTT messages.
func handleMqttMessage(topic string, payload string) {
	for _, handler := range HANDLERS {
		handler(topic, payload)
	}
}

// alertFunc is a function type for sending alerts
type alertFunc func(string)

// Default alert function
var currentAlertFunc alertFunc = alertAll

func alertAll(message string) {
	sendSlackAlert(message)
	sendEmailAlert("TeslaMate Alert", message)
}
