package types

import (
	"testing"
)

func TestConfig(t *testing.T) {
	// Test that Config struct can be instantiated and fields accessed
	config := &Config{}
	
	// Test MQTT config
	config.MQTT.BrokerURL = "tcp://localhost:1883"
	config.MQTT.Topic = "teslamate/cars/1"
	config.MQTT.Username = "test"
	config.MQTT.Password = "test"
	
	if config.MQTT.BrokerURL != "tcp://localhost:1883" {
		t.Error("MQTT BrokerURL not set correctly")
	}
	
	// Test Slack config
	config.Slack.WebhookURL = "https://hooks.slack.com/test"
	if config.Slack.WebhookURL != "https://hooks.slack.com/test" {
		t.Error("Slack WebhookURL not set correctly")
	}
	
	// Test Email config
	config.Email.SMTPHost = "smtp.test.com"
	config.Email.SMTPPort = 587
	if config.Email.SMTPPort != 587 {
		t.Error("Email SMTPPort not set correctly")
	}
	
	// Test Alert configs
	config.Alerts.Range.ThresholdKm = 100
	config.Alerts.Range.Increment = 10
	if config.Alerts.Range.ThresholdKm != 100 {
		t.Error("Range ThresholdKm not set correctly")
	}
	
	config.Alerts.InteriorTemp.ThresholdC = 35
	config.Alerts.InteriorTemp.Increment = 2
	if config.Alerts.InteriorTemp.ThresholdC != 35 {
		t.Error("InteriorTemp ThresholdC not set correctly")
	}
	
	config.Alerts.TPMS.LowPressureBar = 2.75
	config.Alerts.TPMS.DeviationBar = 0.2
	if config.Alerts.TPMS.LowPressureBar != 2.75 {
		t.Error("TPMS LowPressureBar not set correctly")
	}
}