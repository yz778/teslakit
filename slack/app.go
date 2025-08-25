package slack

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"teslakit/pkg/types"
	"time"

	"github.com/slack-go/slack"
	"github.com/slack-go/slack/socketmode"
)

// SlackApp represents the Slack application
type SlackApp struct {
	client           *slack.Client
	socketClient     *socketmode.Client
	config           *types.Config
	vehicleDataStore *types.VehicleDataStore
	connected        chan bool
	reverseGeocode   func(lat, lon float64) (string, error)
}

// NewSlackApp creates a new Slack application instance
func NewSlackApp(config *types.Config, vehicleDataStore *types.VehicleDataStore, reverseGeocode func(lat, lon float64) (string, error)) *SlackApp {
	botToken := config.Slack.BotToken
	appToken := config.Slack.AppToken

	if botToken == "" || appToken == "" {
		log.Println("SLACK_BOT_TOKEN or SLACK_APP_TOKEN not set. Slack app will not start.")
		return nil
	}

	api := slack.New(
		botToken,
		slack.OptionDebug(false),
		slack.OptionLog(log.New(os.Stdout, "", log.Lshortfile|log.LstdFlags)),
		slack.OptionAppLevelToken(appToken),
	)

	socketClient := socketmode.New(
		api,
		socketmode.OptionDebug(false),
		socketmode.OptionLog(log.New(os.Stdout, "", log.Lshortfile|log.LstdFlags)),
	)

	return &SlackApp{
		client:           api,
		socketClient:     socketClient,
		config:           config,
		vehicleDataStore: vehicleDataStore,
		connected:        make(chan bool, 1),
		reverseGeocode:   reverseGeocode,
	}
}

// Start starts the Slack app in socket mode
func (app *SlackApp) Start(ctx context.Context) error {
	if app == nil {
		log.Println("Slack app not initialized. Skipping Slack functionality.")
		return nil
	}

	log.Println("Starting Slack app in socket mode...")

	// Start event handling in a separate goroutine
	go app.handleEvents(ctx)

	// RunContext will block and handle the connection lifecycle
	// It automatically handles reconnections, so we don't need to manage that manually
	err := app.socketClient.RunContext(ctx)
	if err != nil && ctx.Err() == nil {
		// Only log error if it's not due to context cancellation
		log.Printf("Slack socket client error: %v", err)
	}

	return err
}

// handleEvents handles incoming Slack events
func (app *SlackApp) handleEvents(ctx context.Context) {
	var connected bool

	for {
		select {
		case <-ctx.Done():
			log.Println("Slack event handler shutting down...")
			return
		case evt := <-app.socketClient.Events:
			switch evt.Type {
			case socketmode.EventTypeSlashCommand:
				cmd, ok := evt.Data.(slack.SlashCommand)
				if !ok {
					log.Printf("Ignored %+v\n", evt)
					continue
				}
				go app.handleSlashCommand(cmd, evt.Request)

			case socketmode.EventTypeInteractive:
				// Handle interactive components if needed
				app.socketClient.Ack(*evt.Request)

			case socketmode.EventTypeConnecting:
				if connected {
					log.Println("Slack connection lost, reconnecting...")
				} else {
					log.Println("Connecting to Slack with Socket Mode...")
				}

			case socketmode.EventTypeConnectionError:
				log.Printf("Slack connection error, will retry automatically...")
				connected = false

			case socketmode.EventTypeConnected:
				if !connected {
					log.Println("Connected to Slack with Socket Mode.")
					connected = true
					// Signal that we're connected
					select {
					case app.connected <- true:
					default:
						// Channel already has a value, don't block
					}
				}

			case socketmode.EventTypeIncomingError:
				// Only log significant errors, not routine connection issues
				if err, ok := evt.Data.(error); ok {
					errStr := err.Error()
					if !isRoutineConnectionError(errStr) {
						log.Printf("Slack incoming error: %v", err)
					}
				}

			case socketmode.EventTypeHello:
				log.Println("Slack WebSocket connection established.")

			default:
				// Reduce noise from unexpected but harmless events
				log.Printf("Slack event: %s", evt.Type)
			}
		}
	}
}

// isRoutineConnectionError checks if an error is a routine connection issue
func isRoutineConnectionError(errStr string) bool {
	routineErrors := []string{
		"use of closed network connection",
		"connection reset by peer",
		"broken pipe",
		"EOF",
	}

	for _, routine := range routineErrors {
		if strings.Contains(errStr, routine) {
			return true
		}
	}
	return false
}

// handleSlashCommand handles slash commands
func (app *SlackApp) handleSlashCommand(cmd slack.SlashCommand, req *socketmode.Request) {
	app.socketClient.Ack(*req)

	switch cmd.Command {
	case "/tesla":
		app.handleTeslaCommand(cmd)
	default:
		response := fmt.Sprintf("Unknown command: %s", cmd.Command)
		_, _, err := app.client.PostMessage(cmd.ChannelID, slack.MsgOptionText(response, false))
		if err != nil {
			log.Printf("Failed to post message: %v", err)
		}
	}
}

func (app *SlackApp) handleTeslaCommand(cmd slack.SlashCommand) {
	app.sendTeslaResponse(cmd.ChannelID, cmd.Text, "")
}

// Response senders with blocks
func (app *SlackApp) sendResponse(channel, text string, blocks []slack.Block, threadTs string) {
	options := []slack.MsgOption{
		slack.MsgOptionText(text, false),
		slack.MsgOptionDisableLinkUnfurl(),  // Prevent link previews
		slack.MsgOptionDisableMediaUnfurl(), // Prevent media previews
	}

	if len(blocks) > 0 {
		options = append(options, slack.MsgOptionBlocks(blocks...))
	}

	if threadTs != "" {
		options = append(options, slack.MsgOptionTS(threadTs))
	}

	_, _, err := app.client.PostMessage(channel, options...)
	if err != nil {
		log.Printf("Failed to post message: %v", err)
	}
}

func (app *SlackApp) sendTeslaResponse(channel, args, threadTs string) {
	// Send typing indicator first
	app.sendResponse(channel, "_Fetching Tesla data..._", nil, threadTs)

	// Get Tesla data handler
	handler := NewTeslaDataHandler(app.config, app.vehicleDataStore, app.reverseGeocode)

	var response string
	if args == "" {
		args = "status"
	}

	response = handler.HandleTeslaSubcommand(args)

	// Send the actual response
	app.sendResponse(channel, response, nil, threadTs)
}

// WaitForConnection waits for the Slack app to be connected with a timeout
func (app *SlackApp) WaitForConnection(timeout time.Duration) bool {
	if app == nil {
		return false
	}

	select {
	case <-app.connected:
		return true
	case <-time.After(timeout):
		return false
	}
}

// SendAlert sends an alert message to a configured Slack channel
func (app *SlackApp) SendAlert(message string) error {
	if app == nil {
		return fmt.Errorf("slack app not initialized")
	}

	// You can configure a specific channel for alerts
	alertChannel := app.config.Slack.AlertChannel
	if alertChannel == "" {
		log.Println("SLACK_ALERT_CHANNEL not configured, skipping Slack alert")
		return nil
	}

	_, _, err := app.client.PostMessage(alertChannel, slack.MsgOptionText(message, false))
	if err != nil {
		return fmt.Errorf("failed to send Slack alert: %v", err)
	}

	log.Printf("Slack alert sent to channel %s: %s", alertChannel, message)
	return nil
}
