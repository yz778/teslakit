package handlers

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	"teslakit/pkg/types"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
)

// PostgresHandler handles database notifications.
type PostgresHandler struct {
	deps        *SharedDependencies
	db          *sqlx.DB
	allHandlers *[]Handler
}

// getConnInfo creates the connection string for PostgreSQL.
func getConnInfo(cfg *types.Config) string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		cfg.Postgres.Host,
		cfg.Postgres.Port,
		cfg.Postgres.User,
		cfg.Postgres.Password,
		cfg.Postgres.DBName,
	)
}

// NewPostgresHandler creates a new PostgresHandler and sets up database triggers.
func NewPostgresHandler(deps *SharedDependencies, allHandlers *[]Handler) (*PostgresHandler, error) {
	conninfo := getConnInfo(deps.Config)

	db, err := sqlx.Connect("postgres", conninfo)
	if err != nil {
		return nil, err
	}

	h := &PostgresHandler{
		deps:        deps,
		db:          db,
		allHandlers: allHandlers,
	}

	if err := h.createTriggers(); err != nil {
		return nil, fmt.Errorf("failed to create database triggers: %w", err)
	}

	return h, nil
}

// createTriggers creates the necessary database functions and triggers if they don't exist.
func (h *PostgresHandler) createTriggers() error {
	// Function to notify on drive start (INSERT)
	_, err := h.db.Exec(`
		CREATE OR REPLACE FUNCTION notify_drive_started()
		RETURNS TRIGGER AS $$
		BEGIN
		  PERFORM pg_notify('drive_started', NEW.id::text);
		  RETURN NEW;
		END;
		$$ LANGUAGE plpgsql;
	`)
	if err != nil {
		return fmt.Errorf("error creating notify_drive_started function: %w", err)
	}

	// Trigger for drive start
	_, err = h.db.Exec(`
		DROP TRIGGER IF EXISTS drives_after_insert_for_start ON drives;
		CREATE TRIGGER drives_after_insert_for_start
		AFTER INSERT ON drives
		FOR EACH ROW
		EXECUTE FUNCTION notify_drive_started();
	`)
	if err != nil {
		return fmt.Errorf("error creating drive_started trigger: %w", err)
	}

	// Function to notify on drive end (UPDATE)
	_, err = h.db.Exec(`
		CREATE OR REPLACE FUNCTION notify_drive_ended()
		RETURNS TRIGGER AS $$
		BEGIN
		  PERFORM pg_notify('drive_ended', NEW.id::text);
		  RETURN NEW;
		END;
		$$ LANGUAGE plpgsql;
	`)
	if err != nil {
		return fmt.Errorf("error creating notify_drive_ended function: %w", err)
	}

	// Trigger for drive end
	_, err = h.db.Exec(`
		DROP TRIGGER IF EXISTS drives_after_update_for_end ON drives;
		CREATE TRIGGER drives_after_update_for_end
		AFTER UPDATE ON drives
		FOR EACH ROW
		WHEN (OLD.end_date IS NULL AND NEW.end_date IS NOT NULL)
		EXECUTE FUNCTION notify_drive_ended();
	`)
	if err != nil {
		return fmt.Errorf("error creating drive_ended trigger: %w", err)
	}

	log.Println("Database triggers for drive events created successfully.")
	return nil
}

// Handle is a placeholder to satisfy the Handler interface.
func (h *PostgresHandler) Handle(topic string, payload string) {
	// This handler doesn't process MQTT messages directly.
}

// ListenForNotifications listens for notifications from the database with automatic reconnection.
func (h *PostgresHandler) ListenForNotifications() {
	for {
		h.listenWithReconnect()
		log.Printf("PostgreSQL listener disconnected, reconnecting in 30 seconds...")
		time.Sleep(30 * time.Second)
	}
}

// listenWithReconnect handles a single connection lifecycle.
func (h *PostgresHandler) listenWithReconnect() {
	conninfo := getConnInfo(h.deps.Config)

	eventCallback := func(ev pq.ListenerEventType, err error) {
		switch ev {
		case pq.ListenerEventConnected:
			log.Printf("PostgreSQL listener connected")
		case pq.ListenerEventDisconnected:
			log.Printf("PostgreSQL listener disconnected: %v", err)
		case pq.ListenerEventReconnected:
			log.Printf("PostgreSQL listener reconnected")
		case pq.ListenerEventConnectionAttemptFailed:
			log.Printf("PostgreSQL listener connection attempt failed: %v", err)
		}
	}

	listener := pq.NewListener(conninfo, 30*time.Second, 30*time.Second, eventCallback)
	defer listener.Close()

	if err := listener.Listen("drive_started"); err != nil {
		log.Printf("Error listening for drive_started notifications: %v", err)
		return
	}
	log.Println("Listening for drive started events...")

	if err := listener.Listen("drive_ended"); err != nil {
		log.Printf("Error listening for drive_ended notifications: %v", err)
		return
	}
	log.Println("Listening for drive ended events...")

	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case n := <-listener.Notify:
			if n == nil {
				log.Printf("Received nil notification, connection lost")
				return
			}

			switch n.Channel {
			case "drive_started":
				h.handleDriveStarted(n.Extra)
			case "drive_ended":
				h.handleDriveEnded(n.Extra)
			}

		case <-ticker.C:
			if err := listener.Ping(); err != nil {
				log.Printf("PostgreSQL listener ping failed: %v", err)
				return
			}
		}
	}
}

// handleDriveStarted processes notifications for new drives.
func (h *PostgresHandler) handleDriveStarted(driveID string) {
	log.Printf("Drive Started: %s", driveID)
	h.sendDriveStartedAlert(driveID)
}

// handleDriveEnded processes notifications for completed drives.
func (h *PostgresHandler) handleDriveEnded(driveID string) {
	log.Printf("Drive Ended: %s", driveID)
	h.sendDriveEndedAlert(driveID)
}

// sendDriveStartedAlert sends an alert for a started drive.
func (h *PostgresHandler) sendDriveStartedAlert(driveID string) {
	var carInfo struct {
		CarID   int    `db:"car_id"`
		CarName string `db:"name"`
	}
	query := `SELECT d.car_id, c.name FROM drives d JOIN cars c ON c.id = d.car_id WHERE d.id = $1`
	err := h.db.Get(&carInfo, query, driveID)
	if err != nil {
		log.Printf("Error getting car info for drive %s: %v", driveID, err)
		return
	}

	vehicleData := h.deps.VehicleDataStore.GetVehicleData()
	if vehicleData == nil {
		log.Printf("Error getting latest vehicle data for car %d", carInfo.CarID)
		h.deps.AlertFunc(fmt.Sprintf("🚗 Drive Started for %s!", carInfo.CarName))
		return
	}

	locationName, err := h.deps.ReverseGeocode(vehicleData.Latitude, vehicleData.Longitude)
	if err != nil {
		log.Printf("Error reverse geocoding location for car %d: %v", carInfo.CarID, err)
		h.deps.AlertFunc(fmt.Sprintf("🚗 Drive Started for %s!", carInfo.CarName))
		return
	}

	message := fmt.Sprintf("🚗 Drive Started for %s near %s", carInfo.CarName, locationName)
	h.deps.AlertFunc(message)
}

// sendDriveEndedAlert sends an alert for a completed drive.
func (h *PostgresHandler) sendDriveEndedAlert(driveID string) {
	drive, err := h.getDrive(driveID)
	if err != nil {
		log.Printf("Error getting drive details: %v", err)
		return
	}

	message := fmt.Sprintf(
		"🏁 Arrived at %s for %s!\n"+
			"From: %s\n"+
			"Distance: %.2f km\n"+
			"Duration: %d min\n"+
			"Max Speed: %d km/h\n"+
			"Avg Outside Temp: %.1f°C\n"+
			"Avg Inside Temp: %.1f°C\n"+
			"Range used: %.2f km",
		drive.Destination,
		drive.CarName,
		drive.Start,
		drive.Distance,
		drive.DurationMin,
		drive.SpeedMax,
		drive.OutsideTempAvg,
		drive.InsideTempAvg,
		drive.StartRatedRangeKM-drive.EndRatedRangeKM,
	)

	h.deps.AlertFunc(message)
}

// getDrive fetches detailed information about a drive from the database.
func (h *PostgresHandler) getDrive(driveID string) (*types.Drive, error) {
	query := `
		SELECT
			d.id,
			c.name as car_name,
			d.start_date,
			d.end_date,
			d.inside_temp_avg,
			d.outside_temp_avg,
			d.speed_max,
			d.duration_min,
			d.distance,
			d.end_km,
			a1.display_name as start,
			a1.latitude as start_latitude,
			a1.longitude as start_longitude,
			a2.display_name as destination,
			a2.latitude as end_latitude,
			a2.longitude as end_longitude,
			d.start_rated_range_km,
			d.end_rated_range_km
		FROM drives d
		INNER JOIN cars c ON d.car_id = c.id
		INNER JOIN addresses a1 ON d.start_address_id = a1.id
		INNER JOIN addresses a2 ON d.end_address_id = a2.id
		WHERE d.id = $1
	`
	var drive types.Drive
	err := h.db.Get(&drive, query, driveID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("drive not found with ID: %s", driveID)
		}
		return nil, err
	}
	return &drive, nil
}
