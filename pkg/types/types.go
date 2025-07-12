package types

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
		WebhookURL string
	}
	Email struct {
		SMTPHost     string
		SMTPPort     int
		SMTPUsername string
		SMTPPassword string
		From         string
		To           string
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
