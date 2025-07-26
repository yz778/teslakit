package types

import "time"

// Geofence defines a geofenced area.
type Geofence struct {
	Name      string  `yaml:"name"`
	Latitude  float64 `yaml:"latitude"`
	Longitude float64 `yaml:"longitude"`
	Radius    float64 `yaml:"radius"`
}

// Drive contains information about a single drive.
type Drive struct {
	ID                int       `db:"id"`
	CarName           string    `db:"car_name"`
	StartDate         time.Time `db:"start_date"`
	EndDate           time.Time `db:"end_date"`
	InsideTempAvg     float64   `db:"inside_temp_avg"`
	OutsideTempAvg    float64   `db:"outside_temp_avg"`
	SpeedMax          int       `db:"speed_max"`
	DurationMin       int       `db:"duration_min"`
	Distance          float64   `db:"distance"`
	EndKM             float64   `db:"end_km"`
	Start             string    `db:"start"`
	StartLatitude     float64   `db:"start_latitude"`
	StartLongitude    float64   `db:"start_longitude"`
	Destination       string    `db:"destination"`
	EndLatitude       float64   `db:"end_latitude"`
	EndLongitude      float64   `db:"end_longitude"`
	StartRatedRangeKM float64   `db:"start_rated_range_km"`
	EndRatedRangeKM   float64   `db:"end_rated_range_km"`
}

// Config holds all application settings.
type Config struct {
	MQTT struct {
		BrokerURL string `envconfig:"MQTT_BROKER_URL" required:"true"`
		ClientID  string `envconfig:"MQTT_CLIENT_ID" required:"true"`
		Topic     string `envconfig:"MQTT_TOPIC" required:"true"`
		Username  string `envconfig:"MQTT_USERNAME"`
		Password  string `envconfig:"MQTT_PASSWORD"`
	}
	Slack struct {
		BotToken     string `envconfig:"SLACK_BOT_TOKEN" required:"true"`
		AppToken     string `envconfig:"SLACK_APP_TOKEN" required:"true"`
		AlertChannel string `envconfig:"SLACK_ALERT_CHANNEL" required:"true"`
		Debug        bool   `envconfig:"SLACK_DEBUG" default:"false"`
	}
	Email struct {
		SMTPHost     string `envconfig:"EMAIL_SMTP_HOST"`
		SMTPPort     int    `envconfig:"EMAIL_SMTP_PORT" default:"587"`
		SMTPUsername string `envconfig:"EMAIL_SMTP_USERNAME"`
		SMTPPassword string `envconfig:"EMAIL_SMTP_PASSWORD"`
		From         string `envconfig:"EMAIL_FROM"`
		To           string `envconfig:"EMAIL_TO"`
	}
	Geoapify struct {
		APIKey string `envconfig:"GEOAPIFY_API_KEY"`
	}
	Postgres struct {
		Host     string `envconfig:"POSTGRES_HOST" default:"localhost"`
		Port     int    `envconfig:"POSTGRES_PORT" default:"5432"`
		User     string `envconfig:"POSTGRES_USER" required:"true"`
		Password string `envconfig:"POSTGRES_PASSWORD" required:"true"`
		DBName   string `envconfig:"POSTGRES_DB" required:"true"`
	}
	Alerts struct {
		Range struct {
			ThresholdKm int `envconfig:"ALERTS_RANGE_THRESHOLD_KM" default:"100"`
			Increment   int `envconfig:"ALERTS_RANGE_INCREMENT" default:"10"`
		}
		InteriorTemp struct {
			ThresholdC int `envconfig:"ALERTS_INTERIOR_TEMP_THRESHOLD_C" default:"35"`
			Increment  int `envconfig:"ALERTS_INTERIOR_TEMP_INCREMENT" default:"5"`
		}
		TPMS struct {
			LowPressureBar float64 `envconfig:"ALERTS_TPMS_LOW_PRESSURE_BAR" default:"2.0"`
			DeviationBar   float64 `envconfig:"ALERTS_TPMS_DEVIATION_BAR" default:"0.3"`
		}
	}
}
