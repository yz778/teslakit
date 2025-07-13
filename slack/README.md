# Slack App Integration

This directory contains the Slack app integration for the Tesla monitoring bot (iooi).

## Features

- **Slash Commands**: Interactive commands for Tesla data
- **Real-time Alerts**: Automatic notifications for vehicle issues
- **Direct Messages**: Chat with the bot for help and information
- **App Mentions**: Mention the bot in channels for assistance

## Available Commands

### Slash Commands
- `/hello` - Get a friendly greeting from the bot
- `/help` - Show all available commands and help information
- `/ping` - Check if the bot is responsive
- `/about` - Learn more about this bot
- `/tesla` - Get Tesla vehicle data from TeslaMate
  - `/tesla alerts` - Show recent alerts
  - `/tesla config` - Show monitoring configuration
  - `/tesla help` - Tesla-specific help

### Interactive Features
- **App Mentions**: Mention `@iooi` in any channel
- **Direct Messages**: Send DMs to the bot for private interactions
- **Real-time Alerts**: Automatic notifications sent to configured channels

## Setup

### 1. Slack App Configuration

Use the provided `slack_app_manifest.yml` to create your Slack app:

1. Go to [Slack API](https://api.slack.com/apps)
2. Click "Create New App" → "From an app manifest"
3. Select your workspace
4. Paste the contents of `slack_app_manifest.yml`
5. Create the app

### 2. Get Tokens

After creating the app:

1. **Bot Token**: Go to "OAuth & Permissions" → copy "Bot User OAuth Token" (starts with `xoxb-`)
2. **App Token**: Go to "Basic Information" → "App-Level Tokens" → Generate token with `connections:write` scope (starts with `xapp-`)

### 3. Environment Variables

Add these to your `.env` file:

```bash
# Slack Bot Configuration
SLACK_BOT_TOKEN=xoxb-your-bot-token-here
SLACK_APP_TOKEN=xapp-your-app-token-here
SLACK_ALERT_CHANNEL=#alerts

# Optional: Keep webhook for fallback
SLACK_WEBHOOK_URL=https://hooks.slack.com/services/...
```

### 4. Install to Workspace

1. Go to "OAuth & Permissions" in your app settings
2. Click "Install to Workspace"
3. Authorize the requested permissions

### 5. Enable Socket Mode

1. Go to "Socket Mode" in your app settings
2. Enable Socket Mode
3. The app will use the App-Level Token for real-time connections

## Architecture

### Files

- `app.go` - Main Slack app implementation with socket mode
- `handlers.go` - Tesla-specific data handlers and formatters
- `README.md` - This documentation

### Integration Points

The Slack app integrates with the main application through:

1. **Configuration**: Shared `types.Config` struct
2. **Alerts**: `SendAlert()` method for notifications
3. **Data Access**: Tesla data handlers for real-time information

### Event Handling

- **Slash Commands**: Handled via Socket Mode
- **App Mentions**: Real-time event processing
- **Direct Messages**: Private bot interactions
- **Interactive Components**: Button/menu interactions (extensible)

## Permissions

The app requires these OAuth scopes (defined in manifest):

- `app_mentions:read` - Read mentions
- `chat:write` - Send messages
- `commands` - Handle slash commands
- `channels:read` - Read channel information
- `chat:write.customize` - Customize message appearance
- `users:read` - Read user information
- `im:history`, `im:read`, `im:write` - Direct message access
- `groups:read` - Read private channel info
- `files:write` - Upload files (future feature)
- `reactions:write` - Add reactions
- `usergroups:read` - Read user groups

## Development

### Testing Commands

Test the bot locally:

```bash
# Set environment variables
export SLACK_BOT_TOKEN=xoxb-...
export SLACK_APP_TOKEN=xapp-...
export SLACK_ALERT_CHANNEL=#test

# Run the application
go run main.go
```

### Adding New Commands

1. Add command to `slack_app_manifest.yml`
2. Update the app manifest in Slack
3. Add handler in `handleSlashCommand()` method
4. Implement command logic in `handlers.go`

### Debugging

Enable debug mode by modifying the client creation:

```go
client := slack.New(botToken, slack.OptionDebug(true))
socketClient := socketmode.New(client, socketmode.OptionDebug(true), ...)
```

## Security

- Tokens are loaded from environment variables
- No sensitive data is logged
- App uses Socket Mode (no public endpoints required)
- Webhook URL is masked in configuration display

## Monitoring

The app logs:
- Connection status
- Command usage
- Alert delivery
- Error conditions

Monitor logs for:
- `Slack app started` - Successful initialization
- `Failed to send Slack alert` - Alert delivery issues
- `Unexpected event type` - Unhandled events