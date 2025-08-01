package handlers

import (
	"sync"
	"teslakit/pkg/config"
	"teslakit/pkg/types"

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
		alertCalled  bool
	)

	alertFunc := func(message string) {
		alertMutex.Lock()
		defer alertMutex.Unlock()
		alertMessage = message
		alertCalled = true
	}

	cfg := config.LoadConfigWithFallback()
	cfg.Postgres.Host = "localhost"
	cfg.Postgres.Port = 5432
	cfg.Postgres.User = "test"
	cfg.Postgres.Password = "password"
	cfg.Postgres.DBName = "teslamate"

	deps := &SharedDependencies{
		Config:           cfg,
		AlertFunc:        alertFunc,
		VehicleDataStore: types.NewVehicleDataStore(),
	}

	allHandlers := []Handler{}

	handler := &PostgresHandler{
		deps:        deps,
		db:          sqlxDB,
		allHandlers: &allHandlers,
	}

	t.Run("should handle drive started notification", func(t *testing.T) {
		alertCalled = false
		alertMessage = "" // Reset alert message

		carRows := sqlmock.NewRows([]string{"car_id", "name"}).AddRow(1, "My Tesla")
		mock.ExpectQuery("^SELECT d.car_id, c.name FROM drives d JOIN cars c ON c.id = d.car_id WHERE d.id = \\$1").WithArgs("1").WillReturnRows(carRows)

		// Mock VehicleDataStore.GetVehicleData
		deps.VehicleDataStore.SetVehicleData(&types.VehicleData{
			Latitude:  34.0522,
			Longitude: -118.2437,
		})

		// Mock ReverseGeocode
		deps.ReverseGeocode = func(lat, lon float64) (string, error) {
			return "Downtown Los Angeles", nil
		}

		handler.handleDriveStarted("1")

		alertMutex.Lock()
		defer alertMutex.Unlock()
		assert.Contains(t, alertMessage, "🚗 Drive Started for My Tesla near Downtown Los Angeles", "Alert message should contain drive started message")
		assert.True(t, alertCalled, "Alert func should have been called for drive started")
	})

	t.Run("should handle drive ended notification", func(t *testing.T) {
		alertCalled = false
		alertMessage = "" // Reset alert message

		driveRows := sqlmock.NewRows([]string{"id", "car_name", "start_date", "end_date", "inside_temp_avg", "outside_temp_avg", "speed_max", "duration_min", "distance", "end_km", "start", "start_latitude", "start_longitude", "destination", "end_latitude", "end_longitude", "start_rated_range_km", "end_rated_range_km"}).
			AddRow(1, "My Tesla", time.Now(), time.Now(), 20.0, 15.0, 100, 30, 50.0, 1000.0, "Start Location", 37.7749, -122.4194, "End Location", 37.3382, -121.8863, 400.0, 350.0)

		mock.ExpectQuery("^SELECT (.+) FROM drives d INNER JOIN cars c ON d.car_id = c.id INNER JOIN addresses a1 ON d.start_address_id = a1.id INNER JOIN addresses a2 ON d.end_address_id = a2.id WHERE d.id = \\$1").WithArgs("1").WillReturnRows(driveRows)

		handler.handleDriveEnded("1")

		alertMutex.Lock()
		defer alertMutex.Unlock()
		assert.Contains(t, alertMessage, "🏁 Arrived at End Location for My Tesla!", "Alert message should contain drive ended message")
		assert.Contains(t, alertMessage, "From: Start Location", "Alert message should contain start location")
		assert.Contains(t, alertMessage, "Distance: 50.00 km", "Alert message should contain distance")
		assert.Contains(t, alertMessage, "Duration: 30 min", "Alert message should contain duration")
		assert.Contains(t, alertMessage, "Max Speed: 100 km/h", "Alert message should contain max speed")
		assert.Contains(t, alertMessage, "Avg Outside Temp: 15.0°C", "Alert message should contain avg outside temp")
		assert.Contains(t, alertMessage, "Avg Inside Temp: 20.0°C", "Alert message should contain avg inside temp")
		assert.Contains(t, alertMessage, "Range used: 50.00 km", "Alert message should contain range used")
	})

	// Verify that all expectations were met
	assert.NoError(t, mock.ExpectationsWereMet())
}
