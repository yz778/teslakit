# Design Document

## Overview

This design document outlines the integration of Google Chat functionality into the existing TeslaKit application. The integration will mirror the existing Slack implementation, providing consistent command handling, alert distribution, and Tesla data querying through Google Chat. The design leverages Google Chat API v1 with service account authentication and follows the established patterns in the codebase.

## Architecture

### High-Level Architecture

The Google Chat integration follows the same architectural pattern as the existing Slack integration:

```
MQTT Broker → Handlers → Alert System → [Email, Slack, Google Chat]
                ↓
Google Chat API ← Bot Commands ← Google Chat Events
```

### Integration Points

1. **Configuration Layer**: Extend `types.Config` to include Google Chat settings
2. **Alert System**: Modify `alertAll()` function to include Google Chat alerts
3. **Command Processing**: Create Google Chat equivalent of Slack command handlers
4. **Event Handling**: Implement Google Chat webhook event processing
5. **Message Formatting**: Adapt existing message formatters for Google Chat cards

## Components and Interfaces

### 1. Configuration Extension

**File**: `pkg/types/types.go`

Add Google Chat configuration to the existing Config struct:

```go
GoogleChat struct {
    ServiceAccountPath string // Path to service account JSON file
    SpaceID           string // Google Chat space ID for alerts
    ProjectID         string // Google Cloud project ID
    Debug             bool   // Enable debug logging
}
```

**Environment Variables**:
- `GOOGLE_CHAT_SERVICE_ACCOUNT_PATH`: Path to service account credentials
- `GOOGLE_CHAT_SPACE_ID`: Target space for alerts
- `GOOGLE_CHAT_PROJECT_ID`: Google Cloud project ID
- `GOOGLE_CHAT_DEBUG`: Enable debug mode

### 2. Google Chat Client

**File**: `googlechat/client.go`

Core client for Google Chat API interactions:

```go
type GoogleChatClient struct {
    service   *chat.Service
    config    *types.Config
    projectID string
}

// Key methods:
- NewGoogleChatClient(config *types.Config) (*GoogleChatClient, error)
- SendMessage(spaceID, text string) error
- SendCard(spaceID string, card *chat.Card) error
```

### 3. Google Chat App

**File**: `googlechat/app.go`

Main application handler similar to `slack/app.go`:

```go
type GoogleChatApp struct {
    client           *GoogleChatClient
    config           *types.Config
    vehicleDataStore *types.VehicleDataStore
    server           *http.Server
}

// Key methods:
- NewGoogleChatApp(config, vehicleDataStore) *GoogleChatApp
- Start(ctx context.Context) error
- SendAlert(message string) error
- handleWebhook(w http.ResponseWriter, r *http.Request)
```

### 4. Command Handlers

**File**: `googlechat/handlers.go`

Tesla data handlers adapted for Google Chat:

```go
type TeslaDataHandler struct {
    config           *types.Config
    app              *GoogleChatApp
    vehicleDataStore *types.VehicleDataStore
}

// Key methods:
- HandleTeslaCommand(args string) *chat.Card
- FormatVehicleStatus(data *VehicleData) *chat.Card
- FormatAlert(alertType, message string) *chat.Card
```

### 5. Message Formatting

**File**: `googlechat/formatting.go`

Google Chat card formatters:

```go
// Key functions:
- CreateStatusCard(data *VehicleData) *chat.Card
- CreateAlertCard(alertType, message string) *chat.Card
- CreateHelpCard() *chat.Card
- CreateErrorCard(message string) *chat.Card
```

## Data Models

### Google Chat Event Structure

```go
type GoogleChatEvent struct {
    Type    string `json:"type"`
    Message struct {
        Name         string `json:"name"`
        Text         string `json:"text"`
        ArgumentText string `json:"argumentText"`
        Sender       struct {
            Name        string `json:"name"`
            DisplayName string `json:"displayName"`
            Type        string `json:"type"`
        } `json:"sender"`
        Space struct {
            Name string `json:"name"`
            Type string `json:"type"`
        } `json:"space"`
    } `json:"message"`
    Space struct {
        Name string `json:"name"`
        Type string `json:"type"`
    } `json:"space"`
    User struct {
        Name        string `json:"name"`
        DisplayName string `json:"displayName"`
        Type        string `json:"type"`
    } `json:"user"`
}
```

### Google Chat Card Structure

Leverage Google Chat's card-based UI for rich formatting:

```go
type StatusCard struct {
    Header   *CardHeader
    Sections []CardSection
}

type CardSection struct {
    Widgets []Widget
}

type Widget struct {
    KeyValue *KeyValue
    TextParagraph *TextParagraph
    Image *Image
}
```

## Error Handling

### Authentication Errors
- **Service Account Issues**: Log error, disable Google Chat functionality
- **Invalid Credentials**: Graceful degradation, continue with other alert methods
- **API Quota Exceeded**: Implement exponential backoff, log warnings

### Network Errors
- **Connection Failures**: Retry with exponential backoff (max 3 attempts)
- **Timeout Errors**: Log error, continue with other alert methods
- **Rate Limiting**: Respect API rate limits, queue messages if necessary

### Message Errors
- **Invalid Space ID**: Log error, skip Google Chat alerts
- **Message Too Large**: Truncate message, add "..." indicator
- **Formatting Errors**: Fall back to plain text format

## Testing Strategy

### Unit Tests

1. **Configuration Tests**
   - Test environment variable parsing
   - Test configuration validation
   - Test missing configuration handling

2. **Client Tests**
   - Test service account authentication
   - Test message sending (with mocked API)
   - Test error handling scenarios

3. **Handler Tests**
   - Test command parsing and routing
   - Test message formatting
   - Test Tesla data integration

4. **Formatting Tests**
   - Test card creation for different data types
   - Test text truncation and formatting
   - Test error message formatting

### Integration Tests

1. **End-to-End Alert Flow**
   - Trigger MQTT message → Verify Google Chat alert sent
   - Test with missing configuration
   - Test with invalid credentials

2. **Command Processing**
   - Send Google Chat message → Verify appropriate response
   - Test various Tesla commands
   - Test error scenarios

3. **Webhook Processing**
   - Send webhook events → Verify proper handling
   - Test authentication verification
   - Test malformed event handling

### Manual Testing

1. **Google Chat Setup**
   - Create test Google Chat space
   - Configure service account
   - Test basic message sending

2. **Command Testing**
   - Test all Tesla commands in Google Chat
   - Verify message formatting
   - Test error responses

3. **Alert Testing**
   - Trigger various alert conditions
   - Verify alerts appear in Google Chat
   - Test alert formatting

## Implementation Considerations

### Authentication
- Use Google Cloud service account for authentication
- Store credentials securely (file path in environment variable)
- Implement credential validation on startup

### Webhook Security
- Verify webhook authenticity using Google's verification methods
- Implement proper HTTPS endpoint for webhook reception
- Add request validation and sanitization

### Message Formatting
- Utilize Google Chat's card-based UI for rich formatting
- Implement fallback to plain text for compatibility
- Maintain consistent styling with Slack integration

### Performance
- Implement connection pooling for HTTP clients
- Add message queuing for high-volume scenarios
- Cache service account credentials appropriately

### Monitoring
- Add metrics for Google Chat API calls
- Log all Google Chat interactions for debugging
- Monitor API quota usage

## Dependencies

### New Go Modules
```go
require (
    google.golang.org/api v0.149.0
    cloud.google.com/go/chat v0.1.0
    golang.org/x/oauth2 v0.13.0
)
```

### Google Cloud APIs
- Google Chat API v1
- Google Cloud IAM (for service account management)

### Configuration Requirements
- Google Cloud project with Chat API enabled
- Service account with Chat API permissions
- Google Chat space for testing and alerts