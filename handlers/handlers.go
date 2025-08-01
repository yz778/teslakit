package handlers

import (
	"teslakit/pkg/types"
)

// Handler defines the interface for MQTT message handlers.
type Handler interface {
	Handle(topic string, payload string)
}

// SharedDependencies provides common dependencies to handlers.
type SharedDependencies struct {
	Config           *types.Config
	AlertFunc        func(string)
	VehicleDataStore *types.VehicleDataStore
	ReverseGeocode   func(lat, lon float64) (string, error)
}
