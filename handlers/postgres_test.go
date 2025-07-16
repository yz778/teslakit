package handlers

import (
	"fmt"
	"os"
	"sync"
	"testing"
	"teslakit/pkg/types"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/jmoiron/sqlx"
)

func TestPostgresHandler(t *testing.T) {
	mockDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}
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

	deps := &SharedDependencies{
		Config: &types.Config{
			Postgres: struct {
				Host     string
				Port     int
				User     string
				Password string
				DBName   string
			}{
				Host:     "localhost",
				Port:     5432,
				User:     "test",
				Password: "password",
				DBName:   "teslamate",
			},
		},
		AlertFunc: alertFunc,
	}

	locationHandler := NewLocationHandler(deps, nil)
	allHandlers := []Handler{
		locationHandler,
	}

	handler := &PostgresHandler{
		deps:       deps,
		db:         sqlxDB,
		allHandlers: &allHandlers,
	}

	rows := sqlmock.NewRows([]string{"id", "car_name", "start_date", "end_date", "inside_temp_avg", "outside_temp_avg", "speed_max", "duration_min", "distance", "end_km", "start", "start_latitude", "start_longitude", "destination", "end_latitude", "end_longitude", "start_rated_range_km", "end_rated_range_km"}).
		AddRow(1, "My Tesla", time.Now(), time.Now(), 20.0, 15.0, 100, 30, 50.0, 1000.0, "Start Location", 37.7749, -122.4194, "End Location", 37.3382, -121.8863, 400.0, 350.0)

	mock.ExpectQuery("^select (.+) from drives d").WithArgs("1").WillReturnRows(rows)

	// Create a temporary geofence file for testing
	geofenceFile, err := os.Create("geofence_test.yaml")
	if err != nil {
		t.Fatalf("Failed to create test geofence file: %v", err)
	}
	defer os.Remove(geofenceFile.Name())
	geofenceFile.WriteString("- name: \"Test\"\n  latitude: 1.0\n  longitude: 1.0\n  radius: 1.0")
	geofenceFile.Close()

	handler.handleNotification("1", geofenceFile.Name())

	if len(locationHandler.geofences) != 1 {
		t.Errorf("Expected 1 geofence, but got %d", len(locationHandler.geofences))
	}

	alertMutex.Lock()
	expectedMessage := fmt.Sprintf(
		"🚗 New Drive detected for %s!\n"+
			"From: %s\n"+
			"To: %s\n"+
			"Distance: %.2f km\n"+
			"Duration: %d min\n"+
			"Max Speed: %d km/h\n"+
			"Avg Outside Temp: %.1f°C\n"+
			"Avg Inside Temp: %.1f°C\n"+
			"Range used: %.2f km",
		"My Tesla",
		"Start Location",
		"End Location",
		50.00,
		30,
		100,
		15.0,
		20.0,
		50.00,
	)
	if alertMessage != expectedMessage {
		t.Errorf("Expected alert message '%s', but got '%s'", expectedMessage, alertMessage)
	}
	alertMutex.Unlock()
}
