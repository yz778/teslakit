package handlers

import (
	"os"
	"sync"
	"teslakit/pkg/config"

	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/assert"
)

func TestPostgresHandler(t *testing.T) {
	mockDB, mock, err := sqlmock.New()
	assert.NoError(t, err, "an error '%s' was not expected when opening a stub database connection")
	defer mockDB.Close()

	sqlxDB := sqlx.NewDb(mockDB, "sqlmock")

	var (
		alertMessage string
		alertMutex   sync.Mutex
	)

	alertFunc := func(message string) {
		alertMutex.Lock()
		defer alertMutex.Unlock()
		alertMessage = message
	}

	cfg := config.LoadConfigWithFallback()
	cfg.Postgres.Host = "localhost"
	cfg.Postgres.Port = 5432
	cfg.Postgres.User = "test"
	cfg.Postgres.Password = "password"
	cfg.Postgres.DBName = "teslamate"

	deps := &SharedDependencies{
		Config:    cfg,
		AlertFunc: alertFunc,
	}

	locationHandler := NewLocationHandler(deps, nil)
	allHandlers := []Handler{
		locationHandler,
	}

	handler := &PostgresHandler{
		deps:        deps,
		db:          sqlxDB,
		allHandlers: &allHandlers,
	}

	rows := sqlmock.NewRows([]string{"id", "car_name", "start_date", "end_date", "inside_temp_avg", "outside_temp_avg", "speed_max", "duration_min", "distance", "end_km", "start", "start_latitude", "start_longitude", "destination", "end_latitude", "end_longitude", "start_rated_range_km", "end_rated_range_km"}).
		AddRow(1, "My Tesla", time.Now(), time.Now(), 20.0, 15.0, 100, 30, 50.0, 1000.0, "Start Location", 37.7749, -122.4194, "End Location", 37.3382, -121.8863, 400.0, 350.0)

	mock.ExpectQuery("^select (.+) from drives d").WithArgs("1").WillReturnRows(rows)

	// Create a temporary geofence file for testing
	geofenceFile, err := os.CreateTemp("", "geofence_test_*.yaml")
	assert.NoError(t, err, "Failed to create test geofence file")
	defer os.Remove(geofenceFile.Name())
	geofenceFile.WriteString("- name: \"Test\"\n  latitude: 1.0\n  longitude: 1.0\n  radius: 1.0")
	geofenceFile.Close()

	handler.handleNotification("1", geofenceFile.Name())
	defer os.Remove(geofenceFile.Name())
	geofenceFile.WriteString("- name: \"Test\"\n  latitude: 1.0\n  longitude: 1.0\n  radius: 1.0")
	geofenceFile.Close()

	handler.handleNotification("1", geofenceFile.Name())

	assert.Len(t, locationHandler.geofences, 1, "Expected 1 geofence")

	alertMutex.Lock()
	defer alertMutex.Unlock()
	assert.Contains(t, alertMessage, "🚗 New Drive detected for My Tesla!", "Alert message should contain drive detection")
	assert.Contains(t, alertMessage, "From: Start Location", "Alert message should contain start location")
	assert.Contains(t, alertMessage, "To: End Location", "Alert message should contain end location")
	assert.Contains(t, alertMessage, "Distance: 50.00 km", "Alert message should contain distance")
	assert.Contains(t, alertMessage, "Duration: 30 min", "Alert message should contain duration")
	assert.Contains(t, alertMessage, "Max Speed: 100 km/h", "Alert message should contain max speed")
	assert.Contains(t, alertMessage, "Avg Outside Temp: 15.0°C", "Alert message should contain avg outside temp")
	assert.Contains(t, alertMessage, "Avg Inside Temp: 20.0°C", "Alert message should contain avg inside temp")
	assert.Contains(t, alertMessage, "Range used: 50.00 km", "Alert message should contain range used")

	// Verify that all expectations were met
	assert.NoError(t, mock.ExpectationsWereMet(), "There were unfulfilled expectations")
}
