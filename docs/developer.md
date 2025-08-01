# Developer Documentation

This document provides a technical overview of the application, including its architecture, components, and configuration.

## Architecture

The application is designed to monitor a Tesla vehicle using data from the Teslamate project. It processes MQTT messages from Teslamate, stores and manages vehicle data, and sends alerts to Slack and email based on predefined rules and database notifications.

```mermaid
graph TD
    A[Teslamate] -->|MQTT| B(MQTT Broker)
    B --> C{teslakit}
    C -->|Alerts| D[Slack]
    C -->|Alerts| E[Email]
    F[Postgres] -->|Notifications| C
    C -->|Updates| G[VehicleDataStore]
    G --> C
```

## Components

### Main Application (`main.go`)

This is the main entry point of the application. It performs the following steps:

1.  **Load Configuration:** Loads the application configuration from environment variables, with support for `.env` files. It uses `envconfig` for structured loading and falls back to manual parsing for backward compatibility.
2.  **Initialize Shared Data Store:** Creates a `VehicleDataStore` to hold and manage the latest vehicle data, accessible by all handlers.
3.  **Initialize Slack App:** Initializes the Slack app, if configured, and starts a goroutine to handle Slack events and commands. It waits for a successful connection before proceeding.
4.  **Initialize MQTT Client:** Connects to the MQTT broker, with a retry mechanism for robust connection.
5.  **Initialize Handlers:** Initializes all message handlers, including `VehicleDataHandler` (which updates the shared data store), `RangeHandler`, `TemperatureHandler`, `TPMSHandler`, and `PostgresHandler`.
6.  **Start Postgres Handler:** If configured, the `PostgresHandler` starts listening for database notifications (e.g., new drive starts/ends).
7.  **Subscribe to MQTT Topics:** Subscribes to the configured MQTT topic (e.g., `teslamate/cars/1/#`) and dispatches incoming messages to the appropriate handlers.
8.  **Graceful Shutdown:** Sets up signal handling for `SIGINT`, `SIGTERM`, and `SIGHUP` to ensure a clean shutdown of the MQTT client and Slack app.
9.  **Email Alerts:** Sends email alerts for critical events via `sendEmailAlert` function.

### Handlers (`handlers/`)

The `handlers/` directory contains the message handlers, which are responsible for processing specific MQTT messages or database notifications and taking appropriate actions, such as sending alerts or updating shared data.

-   **`handlers/handlers.go`**: Defines the `Handler` interface that all message handlers must implement, and the `SharedDependencies` struct which provides common resources (config, alert function, vehicle data store, geocoding) to all handlers.
-   **`handlers/helpers.go`**: Provides utility functions for formatting alert messages, such as `formatAlertWithContext` and `formatListAlert`.
-   **`handlers/postgres.go`**: Listens for notifications from the PostgreSQL database (e.g., new drive inserts or updates indicating drive completion). It creates necessary database functions and triggers, and then sends alerts for drive starts and detailed summaries for completed drives, utilizing the `VehicleDataStore` for current location information.
-   **`handlers/range.go`**: Monitors the vehicle's estimated battery range (`est_battery_range_km`) and sends an alert if it drops below a configured threshold, with subsequent alerts triggered only after a specified increment in range decrease. It includes vehicle status context (openings, security, charging) in the alert.
-   **`handlers/temperature.go`**: Monitors the vehicle's interior temperature (`inside_temp`) and sends an alert if it exceeds a configured threshold, with subsequent alerts triggered only after a specified increment in temperature increase. It includes vehicle status context (openings, security, climate status) in the alert.
-   **`handlers/tpms.go`**: Monitors the vehicle's tire pressure (all four tires) and soft warnings. It sends an alert for low pressure, significant deviation from average pressure, or active soft warnings. The alert includes detailed tire pressure readings and vehicle status context.
-   **`handlers/vehicle_data.go`**: This is a crucial handler that processes all incoming MQTT messages related to vehicle data. It parses the payload based on the topic and updates the centralized `VehicleDataStore` (`pkg/types/vehicle_data.go`) with the latest information. This ensures that other handlers and the Slack app always have access to the most current vehicle status.

### Pkg (`pkg/`)

The `pkg/` directory contains shared packages used across the application, promoting code reusability and modularity.

-   **`pkg/config/config.go`**: Manages application configuration. It uses `github.com/kelseyhightower/envconfig` for structured loading of environment variables into the `types.Config` struct, with a fallback mechanism to manual parsing for compatibility. It also handles loading from `.env` files.
-   **`pkg/geocode/geocode.go`**: Provides functionality for reverse geocoding (converting latitude/longitude coordinates to a human-readable location name) using the Geoapify API. This is used for location-based alerts.
-   **`pkg/types/types.go`**: Defines core data structures used throughout the application, including the `Config` struct (which holds all application settings with `envconfig` tags) and the `Drive` struct (for PostgreSQL drive data).
-   **`pkg/types/vehicle_data.go`**: Defines the `VehicleData` struct, which represents the comprehensive state of the Tesla vehicle, and the `VehicleDataStore` struct, which provides a thread-safe mechanism for storing and retrieving the latest `VehicleData`. It also includes helper methods like `GetOpeningsStatus`, `GetSecurityStatus`, and `GetChargingInsights` for generating summary strings.

### Slack (`slack/`)

The `slack/` directory contains the Slack integration components, enabling interactive commands and alerts within Slack. For detailed setup instructions, refer to [`slack.md`](slack.md).

-   **`slack/app.go`**: Contains the main logic for the Slack integration, including starting the Socket Mode client, handling incoming events (slash commands, interactive components), and managing the connection lifecycle. It also provides the `SendAlert` function for sending messages to configured Slack channels.
-   **`slack/handlers.go`**: Defines the `TeslaDataHandler` which processes `/tesla` slash commands. It formats and presents various vehicle data (status, alerts, configuration) to the user in Slack, leveraging the `VehicleDataStore` and geocoding services.
-   **`slack/slack_app_manifest.yml`**: The Slack app manifest file, used for creating and configuring the Slack application with necessary permissions and features (e.g., slash commands, bot user).

## Configuration

The application is configured primarily through environment variables. It supports loading these variables from a `.env` file. The following categories of settings are available:

-   `MQTT`: Settings for connecting to the MQTT broker, including `MQTT_BROKER_URL`, `MQTT_CLIENT_ID`, `MQTT_TOPIC`, `MQTT_USERNAME`, and `MQTT_PASSWORD`.
-   `Slack`: Settings for Slack integration, including `SLACK_BOT_TOKEN`, `SLACK_APP_TOKEN`, `SLACK_ALERT_CHANNEL` (for general alerts), and `SLACK_DEBUG`.
-   `Email`: Settings for sending email alerts, including `EMAIL_SMTP_HOST`, `EMAIL_SMTP_PORT`, `EMAIL_SMTP_USERNAME`, `EMAIL_SMTP_PASSWORD`, `EMAIL_FROM`, and `EMAIL_TO`.
-   `Geoapify`: Settings for the Geoapify location service, specifically `GEOAPIFY_API_KEY`.
-   `Postgres`: Settings for connecting to the PostgreSQL database, including `POSTGRES_HOST`, `POSTGRES_PORT`, `POSTGRES_USER`, `POSTGRES_PASSWORD`, and `POSTGRES_DB`.
-   `Alerts`: Settings for various alert thresholds:
    -   `ALERTS_RANGE_THRESHOLD_KM`: Battery range (in km) below which an alert is triggered.
    -   `ALERTS_RANGE_INCREMENT`: The range decrease (in km) required to trigger subsequent alerts after the initial one.
    -   `ALERTS_INTERIOR_TEMP_THRESHOLD_C`: Interior temperature (in Celsius) above which an alert is triggered.
    -   `ALERTS_INTERIOR_TEMP_INCREMENT`: The temperature increase (in Celsius) required to trigger subsequent alerts after the initial one.
    -   `ALERTS_TPMS_LOW_PRESSURE_BAR`: Tire pressure (in bar) below which an alert is triggered.
    -   `ALERTS_TPMS_DEVIATION_BAR`: The maximum allowed deviation (in bar) from the average tire pressure before an alert is triggered.
