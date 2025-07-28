# Developer Documentation

This document provides a technical overview of the application, including its architecture, components, and configuration.

## Architecture

The application is designed to monitor a Tesla vehicle using data from the Teslamate project. It processes MQTT messages from Teslamate, and sends alerts to Slack based on predefined rules.

```mermaid
graph TD
    A[Teslamate] -->|MQTT| B(MQTT Broker)
    B --> C{teslakit}
    C -->|Alerts| D[Slack]
    C -->|Alerts| E[Email]
    F[Postgres] -->|Notifications| C
```

## Components

### Main Application (`main.go`)

This is the main entry point of the application. It performs the following steps:

1. **Load configuration:** Loads the application configuration from a `.env` file and `geofence.yaml`.
2. **Initialize Slack app:** Initializes the Slack app and starts a goroutine to handle Slack events.
3. **Initialize MQTT client:** Initializes the MQTT client and connects to the broker.
4. **Initialize handlers:** Initializes all the message handlers, including `PostgresHandler` which listens for database notifications.
5. **Subscribe to MQTT topics:** Subscribes to the appropriate MQTT topics and passes the incoming messages to the handlers.
6. **Start MQTT client:** Starts the MQTT client and waits for messages.
7. **Email Alerts:** Sends email alerts for critical events.

### Handlers (`handlers/`)

The `handlers/` directory contains the message handlers, which are responsible for processing specific MQTT messages and taking appropriate actions.

- **`handlers/handlers.go`**: Defines the `Handler` interface that all message handlers must implement.
- **`handlers/location.go`**: Monitors the vehicle's location against predefined geofences and sends alerts upon entry or exit. It also dynamically updates geofences based on Postgres notifications.
- **`handlers/postgres.go`**: Listens for notifications from the PostgreSQL database (e.g., new drive inserts) and triggers relevant actions, such as sending drive summary alerts and updating geofences in the `LocationHandler`.
- **`handlers/range.go`**: Monitors the vehicle's estimated battery range and sends an alert if it drops below a configured threshold.
- **`handlers/temperature.go`**: Monitors the vehicle's interior temperature and sends an alert if it exceeds a configured threshold.
- **`handlers/tpms.go`**: Monitors the vehicle's tire pressure and sends an alert for low pressure or significant deviation.
- **`handlers/vehicle_data.go`**: Processes all MQTT messages and updates the shared vehicle data store.

### Pkg (`pkg/`)

The `pkg/` directory contains shared packages used by the application.

- **`pkg/config/config.go`**: Handles loading application configuration from environment variables and YAML files (e.g., `geofence.yaml`).
- **`pkg/types/types.go`**: Defines the `Config` struct, which holds all application settings, and other shared data structures like `Geofence` and `Drive`.
- **`pkg/types/vehicle_data.go`**: Defines the `VehicleData` struct and the `VehicleDataStore` for managing vehicle data.

### Slack (`slack/`)

The `slack/` directory contains the Slack integration. For detailed setup instructions, see [`slack.md`](slack.md).

- **`slack/app.go`**: Contains the main logic for the Slack integration.
- **`slack/handlers.go`**: Defines handlers for Slack events.
- **`slack/slack_app_manifest.yml`**: The Slack app manifest.

## Configuration

The application is configured using a `.env` file. The following sections are available:

- `MQTT`: Settings for connecting to the MQTT broker.
- `Slack`: Settings for Slack integration.
- `Email`: Settings for sending email alerts.
- `Geoapify`: Settings for the Geoapify location service.
- `Alerts`: Settings for various alert thresholds.

## Database

The following function and trigger needs to be added to the Teslamate Database

```postgresql
CREATE OR REPLACE FUNCTION notify_drives_insert()
RETURNS TRIGGER AS $$
BEGIN
  PERFORM pg_notify('drives_insert', NEW.id::text);
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;


CREATE TRIGGER drives_insert_notify
AFTER INSERT ON drives
FOR EACH ROW
EXECUTE FUNCTION notify_drives_insert();
```