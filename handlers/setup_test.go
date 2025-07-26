package handlers

import (
	"os"
	"sync"

	"teslakit/pkg/config"
	"teslakit/pkg/types"
)

// mockAlert a mock alert function for testing
type mockAlert struct {
	mutex   sync.Mutex
	message string
}

func (m *mockAlert) alert(message string) {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	m.message = message
}

func (m *mockAlert) getMessage() string {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	return m.message
}

// setup creates a mock configuration and alert function for testing
func setup() (*types.Config, *mockAlert) {
	os.Setenv("MQTT_BROKER_URL", "tcp://localhost:1883")
	os.Setenv("MQTT_CLIENT_ID", "test_client")
	os.Setenv("MQTT_TOPIC", "teslamate/cars/1")
	os.Setenv("SLACK_BOT_TOKEN", "test_token")
	os.Setenv("SLACK_APP_TOKEN", "test_app_token")
	os.Setenv("SLACK_ALERT_CHANNEL", "test_channel")
	os.Setenv("EMAIL_SMTP_HOST", "smtp.test.com")
	os.Setenv("EMAIL_SMTP_PORT", "587")
	os.Setenv("EMAIL_SMTP_USERNAME", "test@test.com")
	os.Setenv("EMAIL_SMTP_PASSWORD", "password")
	os.Setenv("EMAIL_FROM", "from@test.com")
	os.Setenv("EMAIL_TO", "to@test.com")
	os.Setenv("GEOAPIFY_API_KEY", "test_key")
	os.Setenv("POSTGRES_USER", "testuser")
	os.Setenv("POSTGRES_PASSWORD", "testpassword")
	os.Setenv("POSTGRES_DB", "testdb")
	os.Setenv("ALERTS_RANGE_THRESHOLD_KM", "100")
	os.Setenv("ALERTS_RANGE_INCREMENT", "10")
	os.Setenv("ALERTS_INTERIOR_TEMP_THRESHOLD_C", "35")
	os.Setenv("ALERTS_INTERIOR_TEMP_INCREMENT", "5")
	os.Setenv("ALERTS_TPMS_LOW_PRESSURE_BAR", "2.0")
	os.Setenv("ALERTS_TPMS_DEVIATION_BAR", "0.3")

	mockAlert := &mockAlert{}
	return config.LoadConfigWithFallback(), mockAlert
}
