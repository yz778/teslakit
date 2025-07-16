package handlers

import (
	"fmt"
	"log"
	"math"
	"strconv"
	"sync"
	"teslakit/pkg/types"
)

// LocationHandler handles geofence alerts.
type LocationHandler struct {
	deps           *SharedDependencies
	geofences      []types.Geofence
	mu             sync.Mutex
	lastLatitude   *float64
	lastLongitude  *float64
	presence       map[string]bool // key: geofence name, value: is present
}

// NewLocationHandler creates a new LocationHandler.
func NewLocationHandler(deps *SharedDependencies, geofences []types.Geofence) *LocationHandler {
	return &LocationHandler{
		deps:      deps,
		geofences: geofences,
		presence:  make(map[string]bool),
	}
}

// UpdateGeofences updates the geofences in a thread-safe way.
func (h *LocationHandler) UpdateGeofences(geofences []types.Geofence) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.geofences = geofences

	// Preserve presence state for existing geofences to avoid re-sending "entered" alerts.
	newPresence := make(map[string]bool)
	for _, geofence := range h.geofences {
		if h.presence[geofence.Name] {
			newPresence[geofence.Name] = h.presence[geofence.Name]
		}
	}
	h.presence = newPresence
}

// Handle processes MQTT messages for location updates.
func (h *LocationHandler) Handle(topic string, payload string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	var (
		latitude  float64
		longitude float64
		err       error
	)

	if topic == h.deps.Config.MQTT.Topic+"/latitude" {
		latitude, err = strconv.ParseFloat(payload, 64)
		if err != nil {
			log.Printf("Failed to parse latitude: %v", err)
			return
		}
		h.lastLatitude = &latitude
	} else if topic == h.deps.Config.MQTT.Topic+"/longitude" {
		longitude, err = strconv.ParseFloat(payload, 64)
		if err != nil {
			log.Printf("Failed to parse longitude: %v", err)
			return
		}
		h.lastLongitude = &longitude
	} else {
		return
	}

	if h.lastLatitude == nil || h.lastLongitude == nil {
		return
	}

	for _, geofence := range h.geofences {
		distance := haversine(*h.lastLatitude, *h.lastLongitude, geofence.Latitude, geofence.Longitude)
		isPresent := distance <= geofence.Radius

		if isPresent && !h.presence[geofence.Name] {
			h.presence[geofence.Name] = true
			message := fmt.Sprintf("🚗 Entered %s", geofence.Name)
			h.deps.AlertFunc(message)
		} else if !isPresent && h.presence[geofence.Name] {
			h.presence[geofence.Name] = false
			message := fmt.Sprintf("🚗 Exited %s", geofence.Name)
			h.deps.AlertFunc(message)
		}
	}
}

// haversine formula to calculate the distance between two lat/lon points
func haversine(lat1, lon1, lat2, lon2 float64) float64 {
	const R = 6371e3 // metres
	phi1 := lat1 * math.Pi / 180
	phi2 := lat2 * math.Pi / 180
	deltaPhi := (lat2 - lat1) * math.Pi / 180
	deltaLambda := (lon2 - lon1) * math.Pi / 180

	a := math.Sin(deltaPhi/2)*math.Sin(deltaPhi/2) +
		math.Cos(phi1)*math.Cos(phi2)*
			math.Sin(deltaLambda/2)*math.Sin(deltaLambda/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return R * c
}
