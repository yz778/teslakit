package slack

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"os"
	"regexp"
	"strings"
	"teslakit/pkg/types"
	"time"

	"github.com/slack-go/slack"
	"github.com/slack-go/slack/slackevents"
	"github.com/slack-go/slack/socketmode"
)

// SlackApp represents the Slack application
type SlackApp struct {
	client       *slack.Client
	socketClient *socketmode.Client
	config       *types.Config
}

// NewSlackApp creates a new Slack application instance
func NewSlackApp(config *types.Config) *SlackApp {
	botToken := os.Getenv("SLACK_BOT_TOKEN")
	appToken := os.Getenv("SLACK_APP_TOKEN")

	if botToken == "" || appToken == "" {
		log.Println("SLACK_BOT_TOKEN or SLACK_APP_TOKEN not set. Slack app will not start.")
		return nil
	}

	client := slack.New(botToken, slack.OptionDebug(false))
	socketClient := socketmode.New(client, socketmode.OptionDebug(false), socketmode.OptionAppToken(appToken))

	return &SlackApp{
		client:       client,
		socketClient: socketClient,
		config:       config,
	}
}

// Start starts the Slack app in socket mode
func (app *SlackApp) Start(ctx context.Context) error {
	if app == nil {
		log.Println("Slack app not initialized. Skipping Slack functionality.")
		return nil
	}

	go app.handleEvents(ctx)
	
	log.Println("Starting Slack app in socket mode...")
	return app.socketClient.RunContext(ctx)
}

// handleEvents handles incoming Slack events
func (app *SlackApp) handleEvents(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case evt := <-app.socketClient.Events:
			switch evt.Type {
			case socketmode.EventTypeSlashCommand:
				cmd, ok := evt.Data.(slack.SlashCommand)
				if !ok {
					log.Printf("Ignored %+v\n", evt)
					continue
				}
				app.handleSlashCommand(cmd, evt.Request)

			case socketmode.EventTypeEventsAPI:
				eventsAPIEvent, ok := evt.Data.(slackevents.EventsAPIEvent)
				if !ok {
					log.Printf("Ignored %+v\n", evt)
					continue
				}
				app.handleEventsAPI(eventsAPIEvent, evt.Request)

			case socketmode.EventTypeInteractive:
				// Handle interactive components if needed
				app.socketClient.Ack(*evt.Request)

			default:
				log.Printf("Unexpected event type received: %s\n", evt.Type)
			}
		}
	}
}

// handleSlashCommand handles slash commands
func (app *SlackApp) handleSlashCommand(cmd slack.SlashCommand, req *socketmode.Request) {
	app.socketClient.Ack(*req)

	switch cmd.Command {
	case "/hello":
		app.handleHelloCommand(cmd)
	case "/help":
		app.handleHelpCommand(cmd)
	case "/ping":
		app.handlePingCommand(cmd)
	case "/about":
		app.handleAboutCommand(cmd)
	case "/tesla":
		app.handleTeslaCommand(cmd)
	default:
		response := fmt.Sprintf("You said %s", cmd.Text)
		app.client.PostMessage(cmd.ChannelID, slack.MsgOptionText(response, false))
	}
}

// handleEventsAPI handles Events API events
func (app *SlackApp) handleEventsAPI(event slackevents.EventsAPIEvent, req *socketmode.Request) {
	app.socketClient.Ack(*req)

	switch event.Type {
	case slackevents.CallbackEvent:
		innerEvent := event.InnerEvent
		switch ev := innerEvent.Data.(type) {
		case *slackevents.AppMentionEvent:
			app.handleAppMention(ev)
		case *slackevents.MessageEvent:
			app.handleDirectMessage(ev)
		}
	}
}

// handleAppMention handles when the bot is mentioned
func (app *SlackApp) handleAppMention(event *slackevents.AppMentionEvent) {
	// Extract command from mention text
	mentionRegex := `<@[^>]+>\s*(.*)`
	re := regexp.MustCompile(mentionRegex)
	matches := re.FindStringSubmatch(event.Text)
	
	var commandText string
	if len(matches) > 1 {
		commandText = strings.TrimSpace(matches[1])
	}
	
	app.handleBotResponse(commandText, event.Channel, event.User, "mention", "")
}

// handleDirectMessage handles direct messages to the bot
func (app *SlackApp) handleDirectMessage(event *slackevents.MessageEvent) {
	// Ignore messages from bots (including ourselves)
	if event.BotID != "" {
		return
	}

	// Only respond to direct messages (channel type 'im')
	if event.ChannelType != "im" {
		return
	}

	app.handleBotResponse(event.Text, event.Channel, event.User, "message", "")
}

// Random response arrays matching TypeScript app
var (
	mentionResponses = []string{
		"Hi there! 👋 How can I help you today?",
		"Hello! I'm here and ready to assist! 😊",
		"Hey! What can I do for you?",
		"Hi! Thanks for mentioning me. What's up?",
		"Hello there! Need any help with something?",
	}

	greetingResponses = []string{
		"Hello! 👋",
		"Hi there! 😊",
		"Hey! How's it going?",
		"Greetings! 🌟",
	}

	thanksResponses = []string{
		"You're welcome! 😊",
		"Happy to help! 🌟",
		"No problem at all! 👍",
		"Glad I could assist! 🤝",
		"Anytime! 😄",
	}
)

// getRandomResponse returns a random response from the given slice
func getRandomResponse(responses []string) string {
	if len(responses) == 0 {
		return "Hello! 👋"
	}
	rand.Seed(time.Now().UnixNano())
	return responses[rand.Intn(len(responses))]
}

// handleBotResponse processes bot responses based on origin and command
func (app *SlackApp) handleBotResponse(text, channel, userID, origin, threadTs string) {
	var trigger, triggerArgs string
	
	// Determine trigger and args based on origin
	switch origin {
	case "command":
		parts := strings.Fields(text)
		if len(parts) > 0 {
			trigger = parts[0]
			if len(parts) > 1 {
				triggerArgs = strings.Join(parts[1:], " ")
			}
		}
	case "mention":
		parts := strings.Fields(text)
		if len(parts) > 0 {
			trigger = parts[0]
			if len(parts) > 1 {
				triggerArgs = strings.Join(parts[1:], " ")
			}
		}
	case "message":
	default:
		parts := strings.Fields(text)
		if len(parts) > 0 {
			trigger = parts[0]
			if len(parts) > 1 {
				triggerArgs = strings.Join(parts[1:], " ")
			}
		}
	}

	// Process trigger action
	switch strings.ToLower(trigger) {
	case "hello":
		response := fmt.Sprintf("Hello there, <@%s>! 👋", userID)
		app.sendResponse(channel, response, nil, threadTs)
	
	case "help":
		app.sendHelpResponse(channel, threadTs)
	
	case "ping":
		response := "🏓 Pong! I'm alive and ready to help!"
		app.sendResponse(channel, response, nil, threadTs)
	
	case "about":
		app.sendAboutResponse(channel, threadTs)
	
	case "tesla":
		app.sendTeslaResponse(channel, triggerArgs, threadTs)
	
	default:
		response := fmt.Sprintf("You said %s", text)
		app.sendResponse(channel, response, nil, threadTs)
	}
}

// Individual command handlers
func (app *SlackApp) handleHelloCommand(cmd slack.SlashCommand) {
	response := fmt.Sprintf("Hello there, <@%s>! 👋", cmd.UserID)
	app.sendResponse(cmd.ChannelID, response, nil, "")
}

func (app *SlackApp) handleHelpCommand(cmd slack.SlashCommand) {
	app.sendHelpResponse(cmd.ChannelID, "")
}

func (app *SlackApp) handlePingCommand(cmd slack.SlashCommand) {
	response := "🏓 Pong! I'm alive and ready to help!"
	app.sendResponse(cmd.ChannelID, response, nil, "")
}

func (app *SlackApp) handleAboutCommand(cmd slack.SlashCommand) {
	app.sendAboutResponse(cmd.ChannelID, "")
}

func (app *SlackApp) handleTeslaCommand(cmd slack.SlashCommand) {
	app.sendTeslaResponse(cmd.ChannelID, cmd.Text, "")
}

// Response senders with blocks
func (app *SlackApp) sendResponse(channel, text string, blocks []slack.Block, threadTs string) {
	options := []slack.MsgOption{slack.MsgOptionText(text, false)}
	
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

func (app *SlackApp) sendHelpResponse(channel, threadTs string) {
	blocks := []slack.Block{
		&slack.SectionBlock{
			Type: slack.MBTSection,
			Text: &slack.TextBlockObject{
				Type: slack.MarkdownType,
				Text: "*Available Commands:*",
			},
		},
		&slack.SectionBlock{
			Type: slack.MBTSection,
			Text: &slack.TextBlockObject{
				Type: slack.MarkdownType,
				Text: "• `hello` - Get a friendly greeting\n• `help` - Show this help message\n• `ping` - Check if the bot is responsive\n• `about` - Learn more about this bot\n• `tesla` - Get Tesla vehicle data from TeslaMate",
			},
		},
		&slack.DividerBlock{
			Type: slack.MBTDivider,
		},
		&slack.SectionBlock{
			Type: slack.MBTSection,
			Text: &slack.TextBlockObject{
				Type: slack.MarkdownType,
				Text: "*Ways to interact:*\n• Use slash commands: `/tesla`\n• Mention me in any channel: `@iooi tesla`\n• Send me a DM: `tesla`\n",
			},
		},
	}
	
	app.sendResponse(channel, "Here are the available commands:", blocks, threadTs)
}

func (app *SlackApp) sendAboutResponse(channel, threadTs string) {
	blocks := []slack.Block{
		&slack.SectionBlock{
			Type: slack.MBTSection,
			Text: &slack.TextBlockObject{
				Type: slack.MarkdownType,
				Text: "*About This Bot* 🤖",
			},
		},
		&slack.SectionBlock{
			Type: slack.MBTSection,
			Text: &slack.TextBlockObject{
				Type: slack.MarkdownType,
				Text: "I'm a Go-powered Slack bot built with the Slack SDK. I'm here to help you monitor your Tesla vehicle through TeslaMate integration!",
			},
		},
		&slack.SectionBlock{
			Type: slack.MBTSection,
			Fields: []*slack.TextBlockObject{
				{
					Type: slack.MarkdownType,
					Text: "*Built with:*\n• Go\n• Slack SDK\n• MQTT Integration\n• Socket Mode",
				},
				{
					Type: slack.MarkdownType,
					Text: "*Features:*\n• Slash commands\n• Event handling\n• Tesla monitoring\n• Real-time alerts",
				},
			},
		},
	}
	
	app.sendResponse(channel, "About this bot", blocks, threadTs)
}

func (app *SlackApp) sendTeslaResponse(channel, args, threadTs string) {
	// Send typing indicator first
	app.sendResponse(channel, "_Fetching Tesla data..._", nil, threadTs)
	
	// Get Tesla data handler
	handler := NewTeslaDataHandler(app.config, app)
	
	var response string
	if args == "" {
		args = "status"
	}
	
	response = handler.HandleTeslaSubcommand(args)
	
	// Send the actual response
	app.sendResponse(channel, response, nil, threadTs)
}


// SendAlert sends an alert message to a configured Slack channel
func (app *SlackApp) SendAlert(message string) error {
	if app == nil {
		return fmt.Errorf("slack app not initialized")
	}

	// You can configure a specific channel for alerts
	alertChannel := os.Getenv("SLACK_ALERT_CHANNEL")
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