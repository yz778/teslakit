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

// NewPostgresHandler creates a new PostgresHandler.
func getConnInfo(cfg *types.Config) string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		cfg.Postgres.Host,
		cfg.Postgres.Port,
		cfg.Postgres.User,
		cfg.Postgres.Password,
		cfg.Postgres.DBName,
	)
}

func NewPostgresHandler(deps *SharedDependencies, allHandlers *[]Handler) (*PostgresHandler, error) {
	conninfo := getConnInfo(deps.Config)

	db, err := sqlx.Connect("postgres", conninfo)
	if err != nil {
		return nil, err
	}

	return &PostgresHandler{
		deps:        deps,
		db:          db,
		allHandlers: allHandlers,
	}, nil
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

// listenWithReconnect handles a single connection lifecycle
func (h *PostgresHandler) listenWithReconnect() {
	conninfo := getConnInfo(h.deps.Config)

	// Event handler for connection events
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

	// Use 30-second intervals for reconnection attempts
	listener := pq.NewListener(conninfo, 30*time.Second, 30*time.Second, eventCallback)
	defer listener.Close()

	err := listener.Listen("drives_insert")
	if err != nil {
		log.Printf("Error listening for notifications: %v", err)
		return
	}

	log.Println("Listening for drive inserts...")

	// Track connection health
	connectionHealthy := true

	// Use a ticker for periodic health checks
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop() // Ensure the ticker is stopped when the function exits

	for {
		select {
		case n := <-listener.Notify:
			// Check if notification is nil (happens when connection is lost)
			if n == nil {
				log.Printf("Received nil notification, connection lost")
				connectionHealthy = false
				return // Exit this connection attempt, will reconnect
			}

			// Connection is working if we receive notifications
			if !connectionHealthy {
				log.Printf("Connection restored, receiving notifications again")
				connectionHealthy = true
			}

			h.handleNotification(n.Extra)

		case <-ticker.C: // Use the ticker's channel for periodic events
			// Regular health check
			err := listener.Ping()
			if err != nil {
				log.Printf("PostgreSQL listener ping failed: %v", err)
				connectionHealthy = false
				return // Exit this connection attempt, will reconnect
			}

			if connectionHealthy {
				log.Printf("PostgreSQL listener health check: OK")
			}
		}
	}
}

func (h *PostgresHandler) handleNotification(driveID string) {
	log.Printf("New drive: %s", driveID)
	h.sendDriveAlert(driveID)
}

func (h *PostgresHandler) sendDriveAlert(driveID string) {
	drive, err := h.getDrive(driveID)
	if err != nil {
		log.Printf("Error getting drive details: %v", err)
		return
	}

	message := fmt.Sprintf(
		"🚗 New Drive detected for %s!\n"+
			"From: %s\n"+
			"To: %s\n"+
			"Distance: %.2f km\n"+
			"Duration: %d min\n"+
			"Max Speed: %d km/h\n"+
			"Avg Outside Temp: %.1f°C\n"+
			"Avg Inside Temp: %.1f°C\n"+
			"Range used: %.2f km",
		drive.CarName,
		drive.Start,
		drive.Destination,
		drive.Distance,
		drive.DurationMin,
		drive.SpeedMax,
		drive.OutsideTempAvg,
		drive.InsideTempAvg,
		drive.StartRatedRangeKM-drive.EndRatedRangeKM,
	)

	h.deps.AlertFunc(message)
}

func (h *PostgresHandler) getDrive(driveID string) (*types.Drive, error) {
	query := `
		select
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
		from drives d
		inner join cars c on d.car_id = c.id
		inner join addresses a1 on d.start_address_id = a1.id
		inner join addresses a2 on d.end_address_id = a2.id
		where d.id = $1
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
