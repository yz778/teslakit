# Slack App Setup Guide

## Quick Start

1. **Create Slack App**:
   - Go to https://api.slack.com/apps
   - Click "Create New App" → "From an app manifest"
   - Paste the contents of `slack_app_manifest.yml`

2. **Get Tokens**:
   - Bot Token: OAuth & Permissions → Bot User OAuth Token (xoxb-...)
   - App Token: Basic Information → App-Level Tokens → Generate (xapp-...)

3. **Configure Environment**:
   ```bash
   SLACK_BOT_TOKEN=xoxb-your-bot-token
   SLACK_APP_TOKEN=xapp-your-app-token
   SLACK_ALERT_CHANNEL=#alerts
   ```

4. **Install & Run**:
   - Install app to workspace
   - Enable Socket Mode
   - Run: `go run main.go`

## Commands Available

- `/hello` - Greeting
- `/help` - Show help
- `/ping` - Test connectivity
- `/about` - Bot information
- `/tesla` - Vehicle status
- `/tesla alerts` - Recent alerts
- `/tesla config` - Configuration

## Features

✅ Real-time Tesla monitoring alerts
✅ Interactive slash commands
✅ Direct message support
✅ App mentions in channels
✅ Socket Mode (no webhooks needed)
✅ Graceful shutdown handling
✅ Comprehensive error handling
✅ Test coverage included

## Integration

The Slack app integrates seamlessly with your existing Tesla monitoring system:
- Shares configuration with main app
- Sends alerts to configured channels
- Provides interactive access to vehicle data
- Maintains existing webhook functionality as fallback