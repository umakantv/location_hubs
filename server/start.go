package server

import (
	"context"
	"net/http"
	"os"

	"github.com/umakantv/location-hubs/database"
	"github.com/umakantv/location-hubs/handlers"

	cachepackage "github.com/umakantv/location-hubs/cache"

	"github.com/umakantv/go-utils/httpserver"
	"github.com/umakantv/go-utils/logger"
	"go.uber.org/zap"
)

// checkAuth implements authentication for the service
func checkAuth(r *http.Request) (bool, httpserver.RequestAuth) {
	auth := r.Header.Get("Authorization")
	if auth == "" {
		return false, httpserver.RequestAuth{}
	}

	// Simple Bearer token check (in production, validate JWT)
	if len(auth) > 7 && auth[:7] == "Bearer " {
		token := auth[7:]
		if token == "secret-token" { // Simple check for demo
			return true, httpserver.RequestAuth{
				Type:   "bearer",
				Client: "user-service-client",
				Claims: map[string]interface{}{"service": "user-service"},
			}
		}
	}

	return false, httpserver.RequestAuth{}
}

func StartServer() {
	// Initialize logger
	logger.Init(logger.LoggerConfig{
		CallerKey:  "file",
		TimeKey:    "timestamp",
		CallerSkip: 1,
	})

	logger.Info("Starting Delivery Hub Service...")

	// Initialize database
	dbConn := database.InitializeDatabase()
	defer dbConn.Close()

	// Initialize cache
	cache := cachepackage.InitializeCache()
	defer cache.Close()

	// Initialize handlers
	deliveryHubHandler := handlers.NewDeliveryHubHandler(dbConn, cache)

	// Create HTTP server with authentication
	server := httpserver.New("8080", checkAuth)

	// Register routes
	server.Register(httpserver.Route{
		Name:     "HealthCheck",
		Method:   "GET",
		Path:     "/health",
		AuthType: "none",
	}, httpserver.HandlerFunc(func(ctx context.Context, w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status": "healthy", "service": "delivery-hub-service"}`))
	}))

	server.Register(httpserver.Route{
		Name:     "ListDeliveryHubs",
		Method:   "GET",
		Path:     "/delivery-hubs",
		AuthType: "bearer",
	}, httpserver.HandlerFunc(deliveryHubHandler.GetDeliveryHubs))

	server.Register(httpserver.Route{
		Name:     "GetDeliveryHub",
		Method:   "GET",
		Path:     "/delivery-hubs/{id}",
		AuthType: "bearer",
	}, httpserver.HandlerFunc(deliveryHubHandler.GetDeliveryHub))

	server.Register(httpserver.Route{
		Name:     "CreateDeliveryHub",
		Method:   "POST",
		Path:     "/delivery-hubs",
		AuthType: "bearer",
	}, httpserver.HandlerFunc(deliveryHubHandler.CreateDeliveryHub))

	server.Register(httpserver.Route{
		Name:     "UpdateDeliveryHub",
		Method:   "PUT",
		Path:     "/delivery-hubs/{id}",
		AuthType: "bearer",
	}, httpserver.HandlerFunc(deliveryHubHandler.UpdateDeliveryHub))

	server.Register(httpserver.Route{
		Name:     "DeleteDeliveryHub",
		Method:   "DELETE",
		Path:     "/delivery-hubs/{id}",
		AuthType: "bearer",
	}, httpserver.HandlerFunc(deliveryHubHandler.DeleteDeliveryHub))

	server.Register(httpserver.Route{
		Name:     "CheckLocations",
		Method:   "POST",
		Path:     "/check-locations",
		AuthType: "bearer",
	}, httpserver.HandlerFunc(deliveryHubHandler.CheckLocations))

	server.Register(httpserver.Route{
		Name:     "BoundaryPolygon",
		Method:   "POST",
		Path:     "/boundary-polygon",
		AuthType: "bearer",
	}, httpserver.HandlerFunc(deliveryHubHandler.BoundaryPolygon))

	logger.Info("Delivery Hub Service started on port 8080")
	logger.Info("Health check: GET /health")
	logger.Info("API endpoints: GET/POST/PUT/DELETE /delivery-hubs")
	logger.Info("Location check: POST /check-locations")
	logger.Info("Boundary polygon: POST /boundary-polygon")

	// Start server
	if err := server.Start(); err != nil {
		logger.Error("Server failed to start", zap.Error(err))
		os.Exit(1)
	}
}
