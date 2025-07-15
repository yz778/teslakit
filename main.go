package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/smtp"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"teslakit/handlers"
	"teslakit/pkg/config"
	"teslakit/pkg/types"
	"teslakit/slack"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/google/uuid"
	"github.com/joho/godotenv"
	"gopkg.in/yaml.v2"
)

var (
	config    types.Config
	geofences []types.Geofence
)

func init() {
	var err error
	geofences, err = config.LoadGeofences("geofence.yaml")
	if err != nil {
		log.Printf("Could not load geofence.yaml, proceeding without geofence data: %v", err)
	}
	if err := godotenv.Load(); err == nil {
		log.Println("Loading .env file")
	}

	config.MQTT.BrokerURL = getEnvAsString("MQTT_BROKER_URL", "")
	config.MQTT.ClientID = uuid.New().String()
	config.MQTT.Topic = getEnvAsString("MQTT_TOPIC", "teslamate/cars/1")
	config.MQTT.Username = getEnvAsString("MQTT_USERNAME", "")
	config.MQTT.Password = getEnvAsString("MQTT_PASSWORD", "")
	config.Slack.WebhookURL = getEnvAsString("SLACK_WEBHOOK_URL", "")
	config.Slack.BotToken = getEnvAsString("SLACK_BOT_TOKEN", "")
	config.Slack.AppToken = getEnvAsString("SLACK_APP_TOKEN", "")
	config.Slack.AlertChannel = getEnvAsString("SLACK_ALERT_CHANNEL", "")
	config.Slack.Debug = getEnvAsBool("SLACK_DEBUG", false)
	config.Email.SMTPPort = getEnvAsInt("EMAIL_SMTP_PORT", 587)
	config.Email.SMTPUsername = getEnvAsString("EMAIL_SMTP_USERNAME", "")
	config.Email.SMTPPassword = getEnvAsString("EMAIL_SMTP_PASSWORD", "")
	config.Email.SMTPHost = getEnvAsString("EMAIL_SMTP_HOST", "")
	config.Email.From = getEnvAsString("EMAIL_FROM", "")
	config.Email.To = getEnvAsString("EMAIL_TO", "")
	config.Geoapify.APIKey = getEnvAsString("GEOAPIFY_API_KEY", "")
	config.Postgres.Host = getEnvAsString("POSTGRES_HOST", "localhost")
	config.Postgres.Port = getEnvAsInt("POSTGRES_PORT", 5432)
	config.Postgres.User = getEnvAsString("POSTGRES_USER", "")
	config.Postgres.Password = getEnvAsString("POSTGRES_PASSWORD", "")
	config.Postgres.DBName = getEnvAsString("POSTGRES_DBNAME", "teslamate")
	config.Alerts.Range.ThresholdKm = getEnvAsInt("ALERT_RANGE_THRESHOLD_KM", 100)
	config.Alerts.Range.Increment = getEnvAsInt("ALERT_RANGE_INCREMENT", 10)
	config.Alerts.InteriorTemp.ThresholdC = getEnvAsInt("ALERT_INTERIOR_TEMP_THRESHOLD_C", 35)
	config.Alerts.InteriorTemp.Increment = getEnvAsInt("ALERT_INTERIOR_TEMP_INCREMENT", 2)
	config.Alerts.TPMS.LowPressureBar = getEnvAsFloat("ALERT_TPMS_LOW_PRESSURE_BAR", 2.75)
	config.Alerts.TPMS.DeviationBar = getEnvAsFloat("ALERT_TPMS_DEVIATION_BAR", 0.2)
}

func getEnvAsBool(key string, defaultValue bool) bool {
	if valueStr := os.Getenv(key); valueStr != "" {
		if value, err := strconv.ParseBool(valueStr); err == nil {
			return value
		}
	}
	return defaultValue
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

func main() {
	// Create context for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Create shared vehicle data store
	vehicleDataStore := types.NewVehicleDataStore()

	// Initialize Slack app
	slackApp := slack.NewSlackApp(&config, vehicleDataStore)

	// Start Slack app in a goroutine if configured
	if slackApp != nil {
		go func() {
			if err := slackApp.Start(ctx); err != nil {
				log.Printf("Slack app error: %v", err)
			}
		}()
		log.Println("Slack app started")
	}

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

	sharedDeps := &handlers.SharedDependencies{
		Config:           &config,
		AlertFunc:        func(message string) { alertAll(message, slackApp) },
		VehicleDataStore: vehicleDataStore,
	}

	// Create handler instances
	allHandlers := []handlers.Handler{
		handlers.NewVehicleDataHandler(sharedDeps), // Add this first to capture all data
		handlers.NewRangeHandler(sharedDeps),
		handlers.NewTemperatureHandler(sharedDeps),
		handlers.NewTPMSHandler(sharedDeps),
		handlers.NewLocationHandler(sharedDeps, geofences),
	}

	// Create and start Postgres handler
	postgresHandler, err := handlers.NewPostgresHandler(sharedDeps, &allHandlers)
	if err != nil {
		log.Printf("Failed to create Postgres handler: %v", err)
	} else {
		go postgresHandler.ListenForNotifications()
		allHandlers = append(allHandlers, postgresHandler)
	}

	// The handleMqttMessage function now uses the new slice
	handleMqttMessage := func(topic string, payload string) {
		for _, handler := range allHandlers {
			handler.Handle(topic, payload)
		}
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
	log.Printf("Received signal %s, shutting down...", sig)

	// Cancel context to stop Slack app
	cancel()

	// Disconnect MQTT client
	client.Disconnect(250) // Wait 250ms for pending work
	log.Printf("MQTT client disconnected, exiting...")
}

// alertFunc is a function type for sending alerts
type alertFunc func(string)

func alertAll(message string, slackApp *slack.SlackApp) {
	sendSlackAlert(message)
	sendEmailAlert("TeslaMate Alert", message)

	// Send alert through Slack app if available
	if slackApp != nil {
		if err := slackApp.SendAlert(message); err != nil {
			log.Printf("Failed to send Slack app alert: %v", err)
		}
	}
}
