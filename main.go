package main

import (
	"context"
	"fmt"
	"log"
	"net/smtp"
	"os"
	"os/signal"
	"runtime/debug"
	"strings"
	"syscall"
	"time"

	"teslakit/handlers"
	"teslakit/pkg/config"
	"teslakit/pkg/geocode"
	"teslakit/pkg/types"
	"teslakit/slack"
	"teslakit/web"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/google/uuid"
)

var (
	appConfig *types.Config
)

func init() {
	// Set log flags to include date, time, and file name
	log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)

	// Load configuration using new envconfig system with fallback
	appConfig = config.LoadConfigWithFallback()

	// Generate unique client ID for MQTT
	appConfig.MQTT.ClientID = uuid.New().String()

}

// sendEmailAlert sends an email alert.
func sendEmailAlert(subject, message string) {
	if appConfig.Email.SMTPHost == "" || appConfig.Email.From == "" || appConfig.Email.To == "" {
		log.Println("Email configuration is incomplete. Skipping email alert.")
		return
	}

	log.Printf("Sending email alert: %s", subject)

	// Compose email
	body := fmt.Sprintf(
		"From: %s\r\n"+
			"To: %s\r\n"+
			"Subject: %s\r\n\r\n%s",
		appConfig.Email.From,
		appConfig.Email.To,
		subject,
		message)

	// SMTP authentication
	var auth smtp.Auth
	if appConfig.Email.SMTPUsername != "" && appConfig.Email.SMTPPassword != "" {
		auth = smtp.PlainAuth("", appConfig.Email.SMTPUsername, appConfig.Email.SMTPPassword, appConfig.Email.SMTPHost)
	}

	// Send email
	err := smtp.SendMail(
		fmt.Sprintf("%s:%d", appConfig.Email.SMTPHost, appConfig.Email.SMTPPort),
		auth,
		appConfig.Email.From,
		[]string{appConfig.Email.To},
		[]byte(body),
	)

	if err != nil {
		log.Printf("Failed to send email alert: %v", err)
	} else {
		log.Println("Email alert sent successfully")
	}
}

func main() {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("Caught panic: %v\n%s", r, debug.Stack())
		}
	}()

	// Create context for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Create shared vehicle data store
	vehicleDataStore := types.NewVehicleDataStore()

	// Create cached geocoder
	cachedGeocoder := geocode.NewCachedGeocoder(appConfig)
	log.Println("Initialized geocoding cache with 1000-entry LRU cache")

	// Initialize Slack app
	slackApp := slack.NewSlackApp(appConfig, vehicleDataStore, cachedGeocoder.ReverseGeocode)

	// Start Slack app and wait for it to be ready if configured
	if slackApp != nil {
		log.Println("Starting Slack app...")
		go func() {
			// Start the Slack app - this will block until context is cancelled
			if err := slackApp.Start(ctx); err != nil {
				log.Printf("Slack app error: %v", err)
			}
		}()

		// Wait for Slack to connect before proceeding
		log.Println("Waiting for Slack connection...")
		if slackApp.WaitForConnection(10 * time.Second) {
			log.Println("Slack app connected successfully")
		} else {
			log.Println("Slack app connection timeout, continuing with MQTT setup")
		}
	}

	// Initialize Web server
	webServer := web.NewWebServer(appConfig, vehicleDataStore, cachedGeocoder.ReverseGeocode)
	go webServer.Start()

	log.Printf("Connecting to %s as %s", appConfig.MQTT.BrokerURL, appConfig.MQTT.ClientID)
	opts := mqtt.NewClientOptions().AddBroker(appConfig.MQTT.BrokerURL).SetClientID(appConfig.MQTT.ClientID)
	opts.SetUsername(appConfig.MQTT.Username)
	opts.SetPassword(appConfig.MQTT.Password)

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

	log.Println("MQTT client connected, setting up handlers before subscribing...")

	sharedDeps := &handlers.SharedDependencies{
		Config:           appConfig,
		AlertFunc:        func(message string) { alertAll(message, slackApp) },
		VehicleDataStore: vehicleDataStore,
		ReverseGeocode:   cachedGeocoder.ReverseGeocode,
	}

	// Create handler instances
	allHandlers := []handlers.Handler{
		handlers.NewVehicleDataHandler(sharedDeps), // Add this first to capture all data
		handlers.NewRangeHandler(sharedDeps),
		handlers.NewTemperatureHandler(sharedDeps),
		handlers.NewTPMSHandler(sharedDeps),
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

	log.Printf("All services initialized. Subscribing to MQTT topic: %s", appConfig.MQTT.Topic)
	if token := client.Subscribe(appConfig.MQTT.Topic+"/#", 0, func(client mqtt.Client, msg mqtt.Message) {
		topic := msg.Topic()
		payload := string(msg.Payload())

		// Suppress healthy message logs to reduce spam (only when payload is "true")
		if !(strings.HasSuffix(topic, "/healthy") && payload == "true") {
			log.Printf("MQTT message received: Topic=%s, Payload=%s", topic, payload)
		}

		handleMqttMessage(topic, payload)
	}); token.Wait() && token.Error() != nil {
		log.Fatalf("Failed to subscribe to topic %s: %v", appConfig.MQTT.Topic, token.Error())
	}

	log.Printf("Successfully subscribed to topic: %s - Ready to process messages", appConfig.MQTT.Topic)

	// Setup signal channel to listen for termination signals
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)

	// Wait for signal - this blocks the main goroutine
	sig := <-sigs
	log.Printf("Received signal %s, shutting down...", sig)

	// Shutdown web server
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()
	if err := webServer.Shutdown(shutdownCtx); err != nil {
		log.Printf("Web server shutdown error: %v", err)
	}

	// Cancel context to stop Slack app
	cancel()

	// Disconnect MQTT client
	client.Disconnect(250) // Wait 250ms for pending work
	log.Printf("MQTT client disconnected, exiting...")
}

// alertFunc is a function type for sending alerts
type alertFunc func(string)

func alertAll(message string, slackApp *slack.SlackApp) {
	sendEmailAlert("TeslaMate Alert", message)

	// Send alert through Slack app if available
	if slackApp != nil {
		if err := slackApp.SendAlert(message); err != nil {
			log.Printf("Failed to send Slack app alert: %v", err)
		}
	}
}
