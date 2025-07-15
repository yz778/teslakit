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
	ID                 int       `db:"id"`
	CarName            string    `db:"car_name"`
	StartDate          time.Time `db:"start_date"`
	EndDate            time.Time `db:"end_date"`
	InsideTempAvg      float64   `db:"inside_temp_avg"`
	OutsideTempAvg     float64   `db:"outside_temp_avg"`
	SpeedMax           int       `db:"speed_max"`
	DurationMin        int       `db:"duration_min"`
	Distance           float64   `db:"distance"`
	EndKM              float64   `db:"end_km"`
	Start              string    `db:"start"`
	StartLatitude      float64   `db:"start_latitude"`
	StartLongitude     float64   `db:"start_longitude"`
	Destination        string    `db:"destination"`
	EndLatitude        float64   `db:"end_latitude"`
	EndLongitude       float64   `db:"end_longitude"`
	StartRatedRangeKM  float64   `db:"start_rated_range_km"`
	EndRatedRangeKM    float64   `db:"end_rated_range_km"`
}

// Config holds all application settings.
type Config struct {
	MQTT struct {
		BrokerURL string
		ClientID  string
		Topic     string
		Username  string
		Password  string
	}
	Slack struct {
		WebhookURL   string
		BotToken     string
		AppToken     string
		AlertChannel string
		Debug        bool
	}
	Email struct {
		SMTPHost     string
		SMTPPort     int
		SMTPUsername string
		SMTPPassword string
		From         string
		To           string
	}
	Geoapify struct {
		APIKey string
	}
	Postgres struct {
		Host     string
		Port     int
		User     string
		Password string
		DBName   string
	}
	Alerts struct {
		Range struct {
			ThresholdKm int
			Increment   int
		}
		InteriorTemp struct {
			ThresholdC int
			Increment  int
		}
		TPMS struct {
			LowPressureBar float64
			DeviationBar   float64
		}
	}
}
