package handlers

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	"teslakit/pkg/config"
	"teslakit/pkg/types"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
)

// PostgresHandler handles database notifications.
type PostgresHandler struct {
	deps       *SharedDependencies
	db         *sqlx.DB
	allHandlers *[]Handler
}

// NewPostgresHandler creates a new PostgresHandler.
func NewPostgresHandler(deps *SharedDependencies, allHandlers *[]Handler) (*PostgresHandler, error) {
	conninfo := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		deps.Config.Postgres.Host,
		deps.Config.Postgres.Port,
		deps.Config.Postgres.User,
		deps.Config.Postgres.Password,
		deps.Config.Postgres.DBName,
	)

	db, err := sqlx.Connect("postgres", conninfo)
	if err != nil {
		return nil, err
	}

	return &PostgresHandler{
		deps:       deps,
		db:         db,
		allHandlers: allHandlers,
	}, nil
}

// Handle is a placeholder to satisfy the Handler interface.
func (h *PostgresHandler) Handle(topic string, payload string) {
	// This handler doesn't process MQTT messages directly.
}

// ListenForNotifications listens for notifications from the database.
func (h *PostgresHandler) ListenForNotifications() {
	conninfo := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		h.deps.Config.Postgres.Host,
		h.deps.Config.Postgres.Port,
		h.deps.Config.Postgres.User,
		h.deps.Config.Postgres.Password,
		h.deps.Config.Postgres.DBName,
	)

	listener := pq.NewListener(conninfo, 10*time.Second, time.Minute, nil)
	err := listener.Listen("drives_insert")
	if err != nil {
		log.Printf("Error listening for notifications: %v", err)
		return
	}

	log.Println("Listening for drive inserts...")
	for {
		select {
		case n := <-listener.Notify:
			log.Printf("New drive inserted: %s", n.Extra)
			geofences, err := config.LoadGeofences("geofence.yaml")
			if err != nil {
				log.Printf("Could not reload geofence.yaml, proceeding with potentially stale geofence data: %v", err)
			} else {
				// a bit of a hack to update the location handler's geofences
				// a better solution would be to have a shared geofence store
				// that both handlers can access
				for _, handler := range *h.allHandlers {
					if lh, ok := handler.(*LocationHandler); ok {
						lh.geofences = geofences
					}
				}
			}
			h.sendDriveAlert(n.Extra)
		case <-time.After(90 * time.Second):
			go func() {
				err := listener.Ping()
				if err != nil {
					log.Printf("Error pinging listener: %v", err)
				}
			}()
		}
	}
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
