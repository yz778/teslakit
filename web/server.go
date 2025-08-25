package web

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"teslakit/pkg/types"
	"teslakit/slack"
)

// WebServer represents the web server
type WebServer struct {
	config           *types.Config
	vehicleDataStore *types.VehicleDataStore
	reverseGeocode   func(lat, lon float64) (string, error)
	server           *http.Server
	teslaHandler     *slack.TeslaDataHandler
}

// NewWebServer creates a new WebServer instance
func NewWebServer(config *types.Config, vehicleDataStore *types.VehicleDataStore, reverseGeocode func(lat, lon float64) (string, error)) *WebServer {
	ws := &WebServer{
		config:           config,
		vehicleDataStore: vehicleDataStore,
		reverseGeocode:   reverseGeocode,
	}
	ws.teslaHandler = slack.NewTeslaDataHandler(config, vehicleDataStore, reverseGeocode)
	return ws
}

// Start starts the web server
func (s *WebServer) Start() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.handleIndex)

	listenAddr := s.config.Web.ListenAddress
	s.server = &http.Server{
		Addr:    listenAddr,
		Handler: mux,
	}

	log.Println("Starting web server on", listenAddr)
	if err := s.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Printf("Failed to start web server: %v", err)
	}
}

// Shutdown gracefully shuts down the web server
func (s *WebServer) Shutdown(ctx context.Context) error {
	if s.server == nil {
		return nil
	}
	log.Println("Shutting down web server...")
	return s.server.Shutdown(ctx)
}

func (s *WebServer) handleIndex(w http.ResponseWriter, r *http.Request) {
	data := s.teslaHandler.GetLatestVehicleData()

	// Check if JSON is requested via Accept header or query parameter
	acceptHeader := r.Header.Get("Accept")
	jsonParam := r.URL.Query().Get("format")
	wantsJSON := strings.Contains(acceptHeader, "application/json") || jsonParam == "json"

	if data == nil {
		if wantsJSON {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(map[string]string{"error": "no vehicle data available"})
		} else {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte("❌ No vehicle data available"))
		}
		return
	}

	if wantsJSON {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(data)
	} else {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		formattedOutput := s.teslaHandler.FormatVehicleStatus(data)
		w.Write([]byte(formattedOutput))
	}
}
