package web

import (
	"fmt"
	"log"
	"net/http"
	"teslakit/pkg/types"
	"teslakit/slack"
)

// WebServer represents the web server
type WebServer struct {
	config           *types.Config
	vehicleDataStore *types.VehicleDataStore
	reverseGeocode   func(lat, lon float64) (string, error)
}

// NewWebServer creates a new WebServer instance
func NewWebServer(config *types.Config, vehicleDataStore *types.VehicleDataStore, reverseGeocode func(lat, lon float64) (string, error)) *WebServer {
	return &WebServer{
		config:           config,
		vehicleDataStore: vehicleDataStore,
		reverseGeocode:   reverseGeocode,
	}
}

// Start starts the web server
func (s *WebServer) Start() {
	http.HandleFunc("/", s.handleIndex)
	log.Println("Starting web server on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatalf("Failed to start web server: %v", err)
	}
}

func (s *WebServer) handleIndex(w http.ResponseWriter, r *http.Request) {
	handler := slack.NewTeslaDataHandler(s.config, s.vehicleDataStore, s.reverseGeocode)
	status := handler.GetVehicleStatusCommand()
	fmt.Fprint(w, status)
}
