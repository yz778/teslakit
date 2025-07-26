package types

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestConfig(t *testing.T) {
	// Test that Config struct can be instantiated and fields accessed
	config := &Config{}

	// Test MQTT config
	config.MQTT.BrokerURL = "tcp://localhost:1883"
	config.MQTT.Topic = "teslamate/cars/1"
	config.MQTT.Username = "test"
	config.MQTT.Password = "test"
	assert.Equal(t, "tcp://localhost:1883", config.MQTT.BrokerURL, "MQTT BrokerURL not set correctly")

	// Test Email config
	config.Email.SMTPHost = "smtp.test.com"
	config.Email.SMTPPort = 587
	assert.Equal(t, 587, config.Email.SMTPPort, "Email SMTPPort not set correctly")

	// Test Alert configs
	config.Alerts.Range.ThresholdKm = 100
	config.Alerts.Range.Increment = 10
	assert.Equal(t, 100, config.Alerts.Range.ThresholdKm, "Range ThresholdKm not set correctly")

	config.Alerts.InteriorTemp.ThresholdC = 35
	config.Alerts.InteriorTemp.Increment = 2
	assert.Equal(t, 35, config.Alerts.InteriorTemp.ThresholdC, "InteriorTemp ThresholdC not set correctly")

	config.Alerts.TPMS.LowPressureBar = 2.75
	config.Alerts.TPMS.DeviationBar = 0.2
	assert.Equal(t, 2.75, config.Alerts.TPMS.LowPressureBar, "TPMS LowPressureBar not set correctly")
}
