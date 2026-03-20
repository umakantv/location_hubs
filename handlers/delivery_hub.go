package handlers

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/umakantv/location-hubs/models"

	"github.com/gorilla/mux"
	"github.com/jmoiron/sqlx"
	"github.com/umakantv/go-utils/cache"
	"github.com/umakantv/go-utils/errs"
	"github.com/umakantv/go-utils/httpserver"
	logger "github.com/umakantv/go-utils/logger"
	"go.uber.org/zap"
)

// DeliveryHubHandler handles delivery hub-related operations
type DeliveryHubHandler struct {
	db    *sqlx.DB
	cache cache.Cache
}

// NewDeliveryHubHandler creates a new delivery hub handler
func NewDeliveryHubHandler(db *sqlx.DB, cache cache.Cache) *DeliveryHubHandler {
	return &DeliveryHubHandler{
		db:    db,
		cache: cache,
	}
}

// logRequest logs the request with the specified format
func (h *DeliveryHubHandler) logRequest(ctx context.Context, level string, _ string, fields ...zap.Field) {
	routeName := httpserver.GetRouteName(ctx)
	method := httpserver.GetRouteMethod(ctx)
	path := httpserver.GetRoutePath(ctx)
	auth := httpserver.GetRequestAuth(ctx)

	// Build log message
	logMsg := time.Now().Format("2006-01-02 15:04:05") + " - " + routeName + " - " + method + " - " + path
	if auth != nil {
		logMsg += " - client:" + auth.Client
	}

	// Add custom fields
	allFields := append([]zap.Field{
		zap.String("route", routeName),
		zap.String("method", method),
		zap.String("path", path),
	}, fields...)

	switch level {
	case "info":
		logger.Info(logMsg, allFields...)
	case "error":
		logger.Error(logMsg, allFields...)
	case "debug":
		logger.Debug(logMsg, allFields...)
	}
}

// GetDeliveryHubs handles GET /delivery-hubs - list all delivery hubs
func (h *DeliveryHubHandler) GetDeliveryHubs(ctx context.Context, w http.ResponseWriter, r *http.Request) {
	h.logRequest(ctx, "info", "Listing delivery hubs")

	// Get optional business_id filter
	businessID := r.URL.Query().Get("business_id")

	// Try cache first
	cacheKey := "delivery_hubs:list"
	if businessID != "" {
		cacheKey = "delivery_hubs:list:business:" + businessID
	}
	if cached, err := h.cache.Get(cacheKey); err == nil {
		h.logRequest(ctx, "debug", "Serving from cache")
		w.Header().Set("Content-Type", "application/json")
		w.Write(cached.([]byte))
		return
	}

	// Query database
	var query string
	var args []interface{}
	if businessID != "" {
		query = "SELECT id, name, business_id, polygons, created_at, updated_at FROM delivery_hubs WHERE business_id = ? ORDER BY created_at DESC"
		args = append(args, businessID)
	} else {
		query = "SELECT id, name, business_id, polygons, created_at, updated_at FROM delivery_hubs ORDER BY created_at DESC"
	}

	rows, err := h.db.Query(query, args...)
	if err != nil {
		h.logRequest(ctx, "error", "Failed to query delivery hubs", zap.Error(err))
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(errs.NewInternalServerError("Database error"))
		return
	}
	defer rows.Close()

	var hubs []models.DeliveryHub
	for rows.Next() {
		var hub models.DeliveryHub
		err := rows.Scan(&hub.ID, &hub.Name, &hub.BusinessID, &hub.Polygons, &hub.CreatedAt, &hub.UpdatedAt)
		if err != nil {
			h.logRequest(ctx, "error", "Failed to scan delivery hub", zap.Error(err))
			continue
		}
		hubs = append(hubs, hub)
	}

	// Cache the result
	response, _ := json.Marshal(hubs)
	h.cache.Set(cacheKey, response, 5*time.Minute)

	h.logRequest(ctx, "info", "Delivery hubs retrieved successfully", zap.Int("count", len(hubs)))

	w.Header().Set("Content-Type", "application/json")
	w.Write(response)
}

// GetDeliveryHub handles GET /delivery-hubs/{id} - get delivery hub by ID
func (h *DeliveryHubHandler) GetDeliveryHub(ctx context.Context, w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := strconv.Atoi(idStr)
	if err != nil {
		h.logRequest(ctx, "error", "Invalid delivery hub ID", zap.String("id", idStr))
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(errs.NewValidationError("Invalid delivery hub ID"))
		return
	}

	h.logRequest(ctx, "info", "Getting delivery hub", zap.Int("hub_id", id))

	// Try cache first
	cacheKey := "delivery_hub:" + idStr
	if cached, err := h.cache.Get(cacheKey); err == nil {
		h.logRequest(ctx, "debug", "Serving delivery hub from cache", zap.Int("hub_id", id))
		w.Header().Set("Content-Type", "application/json")
		w.Write(cached.([]byte))
		return
	}

	// Query database
	var hub models.DeliveryHub
	err = h.db.QueryRow("SELECT id, name, business_id, polygons, created_at, updated_at FROM delivery_hubs WHERE id = ?", id).
		Scan(&hub.ID, &hub.Name, &hub.BusinessID, &hub.Polygons, &hub.CreatedAt, &hub.UpdatedAt)

	if err == sql.ErrNoRows {
		h.logRequest(ctx, "info", "Delivery hub not found", zap.Int("hub_id", id))
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(errs.NewNotFoundError("Delivery hub not found"))
		return
	}
	if err != nil {
		h.logRequest(ctx, "error", "Failed to query delivery hub", zap.Error(err), zap.Int("hub_id", id))
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(errs.NewInternalServerError("Database error"))
		return
	}

	// Cache the result
	response, _ := json.Marshal(hub)
	h.cache.Set(cacheKey, response, 10*time.Minute)

	h.logRequest(ctx, "info", "Delivery hub retrieved successfully", zap.Int("hub_id", id))

	w.Header().Set("Content-Type", "application/json")
	w.Write(response)
}

// CreateDeliveryHub handles POST /delivery-hubs - create a new delivery hub
func (h *DeliveryHubHandler) CreateDeliveryHub(ctx context.Context, w http.ResponseWriter, r *http.Request) {
	var req models.CreateDeliveryHubRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logRequest(ctx, "error", "Invalid request body", zap.Error(err))
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(errs.NewValidationError("Invalid JSON"))
		return
	}

	// Validate input
	if req.Name == "" {
		h.logRequest(ctx, "error", "Missing required field: name", zap.String("name", req.Name))
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(errs.NewValidationError("Name is required"))
		return
	}
	if req.BusinessID == "" {
		h.logRequest(ctx, "error", "Missing required field: business_id")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(errs.NewValidationError("Business ID is required"))
		return
	}
	if len(req.Polygons) == 0 {
		h.logRequest(ctx, "error", "Missing required field: polygons")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(errs.NewValidationError("At least one polygon is required"))
		return
	}

	h.logRequest(ctx, "info", "Creating delivery hub", zap.String("name", req.Name), zap.String("business_id", req.BusinessID))

	// Serialize polygons to JSON
	polygonsJSON, err := json.Marshal(req.Polygons)
	if err != nil {
		h.logRequest(ctx, "error", "Failed to serialize polygons", zap.Error(err))
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(errs.NewValidationError("Invalid polygons format"))
		return
	}

	// Insert delivery hub
	result, err := h.db.Exec("INSERT INTO delivery_hubs (name, business_id, polygons, created_at, updated_at) VALUES (?, ?, ?, ?, ?)",
		req.Name, req.BusinessID, polygonsJSON, time.Now(), time.Now())
	if err != nil {
		h.logRequest(ctx, "error", "Failed to create delivery hub", zap.Error(err))
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(errs.NewInternalServerError("Failed to create delivery hub"))
		return
	}

	id, _ := result.LastInsertId()
	hubID := int(id)

	// Clear caches
	h.cache.Delete("delivery_hubs:list")
	h.cache.Delete("delivery_hubs:list:business:" + req.BusinessID)

	h.logRequest(ctx, "info", "Delivery hub created successfully", zap.Int("hub_id", hubID))

	// Return created delivery hub
	hub := models.DeliveryHub{
		ID:         hubID,
		Name:       req.Name,
		BusinessID: req.BusinessID,
		Polygons:   req.Polygons,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(hub)
}

// UpdateDeliveryHub handles PUT /delivery-hubs/{id} - update delivery hub
func (h *DeliveryHubHandler) UpdateDeliveryHub(ctx context.Context, w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := strconv.Atoi(idStr)
	if err != nil {
		h.logRequest(ctx, "error", "Invalid delivery hub ID", zap.String("id", idStr))
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(errs.NewValidationError("Invalid delivery hub ID"))
		return
	}

	var req models.UpdateDeliveryHubRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logRequest(ctx, "error", "Invalid request body", zap.Error(err))
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(errs.NewValidationError("Invalid JSON"))
		return
	}

	h.logRequest(ctx, "info", "Updating delivery hub", zap.Int("hub_id", id))

	// Build update query dynamically
	setParts := []string{}
	args := []interface{}{}

	if req.Name != nil {
		setParts = append(setParts, "name = ?")
		args = append(args, *req.Name)
	}
	if req.Polygons != nil {
		polygonsJSON, err := json.Marshal(*req.Polygons)
		if err != nil {
			h.logRequest(ctx, "error", "Failed to serialize polygons", zap.Error(err))
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(errs.NewValidationError("Invalid polygons format"))
			return
		}
		setParts = append(setParts, "polygons = ?")
		args = append(args, polygonsJSON)
	}

	if len(setParts) == 0 {
		h.logRequest(ctx, "error", "No fields to update", zap.Int("hub_id", id))
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(errs.NewValidationError("No fields to update"))
		return
	}

	setParts = append(setParts, "updated_at = ?")
	args = append(args, time.Now())
	args = append(args, id)

	query := "UPDATE delivery_hubs SET " + strings.Join(setParts, ", ") + " WHERE id = ?"
	result, err := h.db.Exec(query, args...)
	if err != nil {
		h.logRequest(ctx, "error", "Failed to update delivery hub", zap.Error(err), zap.Int("hub_id", id))
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(errs.NewInternalServerError("Failed to update delivery hub"))
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		h.logRequest(ctx, "info", "Delivery hub not found for update", zap.Int("hub_id", id))
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(errs.NewNotFoundError("Delivery hub not found"))
		return
	}

	// Clear caches
	h.cache.Delete("delivery_hubs:list")
	h.cache.Delete("delivery_hub:" + idStr)

	h.logRequest(ctx, "info", "Delivery hub updated successfully", zap.Int("hub_id", id))

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Delivery hub updated successfully"})
}

// DeleteDeliveryHub handles DELETE /delivery-hubs/{id} - delete delivery hub
func (h *DeliveryHubHandler) DeleteDeliveryHub(ctx context.Context, w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := strconv.Atoi(idStr)
	if err != nil {
		h.logRequest(ctx, "error", "Invalid delivery hub ID", zap.String("id", idStr))
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(errs.NewValidationError("Invalid delivery hub ID"))
		return
	}

	h.logRequest(ctx, "info", "Deleting delivery hub", zap.Int("hub_id", id))

	// Get business_id before deleting for cache invalidation
	var businessID string
	err = h.db.QueryRow("SELECT business_id FROM delivery_hubs WHERE id = ?", id).Scan(&businessID)
	if err != nil && err != sql.ErrNoRows {
		h.logRequest(ctx, "error", "Failed to get business_id", zap.Error(err), zap.Int("hub_id", id))
	}

	// Delete delivery hub
	result, err := h.db.Exec("DELETE FROM delivery_hubs WHERE id = ?", id)
	if err != nil {
		h.logRequest(ctx, "error", "Failed to delete delivery hub", zap.Error(err), zap.Int("hub_id", id))
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(errs.NewInternalServerError("Failed to delete delivery hub"))
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		h.logRequest(ctx, "info", "Delivery hub not found for deletion", zap.Int("hub_id", id))
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(errs.NewNotFoundError("Delivery hub not found"))
		return
	}

	// Clear caches
	h.cache.Delete("delivery_hubs:list")
	h.cache.Delete("delivery_hubs:list:business:" + businessID)
	h.cache.Delete("delivery_hub:" + idStr)

	h.logRequest(ctx, "info", "Delivery hub deleted successfully", zap.Int("hub_id", id))

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Delivery hub deleted successfully"})
}

// CheckLocations handles POST /check-locations - check if locations are within delivery hub polygons
func (h *DeliveryHubHandler) CheckLocations(ctx context.Context, w http.ResponseWriter, r *http.Request) {
	var req models.CheckLocationsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logRequest(ctx, "error", "Invalid request body", zap.Error(err))
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(errs.NewValidationError("Invalid JSON"))
		return
	}

	// Validate input
	if req.BusinessID == "" {
		h.logRequest(ctx, "error", "Missing required field: business_id")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(errs.NewValidationError("Business ID is required"))
		return
	}
	if len(req.Locations) == 0 {
		h.logRequest(ctx, "error", "Missing required field: locations")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(errs.NewValidationError("At least one location is required"))
		return
	}

	// Validate each location
	for i, loc := range req.Locations {
		if loc.ID == "" {
			h.logRequest(ctx, "error", "Missing location ID", zap.Int("index", i))
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(errs.NewValidationError("Location ID is required"))
			return
		}
	}

	h.logRequest(ctx, "info", "Checking locations", zap.String("business_id", req.BusinessID), zap.Int("location_count", len(req.Locations)))

	// Get all delivery hubs for this business (scan polygons as string, parse manually)
	rows, err := h.db.Query("SELECT id, name, business_id, polygons, created_at, updated_at FROM delivery_hubs WHERE business_id = ?", req.BusinessID)
	if err != nil {
		h.logRequest(ctx, "error", "Failed to query delivery hubs", zap.Error(err))
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(errs.NewInternalServerError("Database error"))
		return
	}
	defer rows.Close()

	var hubs []models.DeliveryHub
	for rows.Next() {
		var hub models.DeliveryHub
		var polygonsStr string
		err := rows.Scan(&hub.ID, &hub.Name, &hub.BusinessID, &polygonsStr, &hub.CreatedAt, &hub.UpdatedAt)
		if err != nil {
			h.logRequest(ctx, "error", "Failed to scan delivery hub", zap.Error(err))
			continue
		}
		// Parse polygons JSON
		if err := json.Unmarshal([]byte(polygonsStr), &hub.Polygons); err != nil {
			h.logRequest(ctx, "error", "Failed to parse polygons JSON", zap.Error(err))
			continue
		}
		hubs = append(hubs, hub)
	}

	// Check each location against all hubs
	results := make([]models.LocationCheckResult, 0, len(req.Locations))
	for _, location := range req.Locations {
		result := models.LocationCheckResult{
			ID:  location.ID,
			Lat: location.Lat,
			Lng: location.Lng,
		}

		// Check if location is within any hub's polygons
		for _, hub := range hubs {
			if h.isLocationInHub(location, hub) {
				result.Hub = &hub
				result.Found = true
				break
			}
		}

		results = append(results, result)
	}

	h.logRequest(ctx, "info", "Locations checked successfully", zap.Int("count", len(results)))

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(results)
}

// isLocationInHub checks if a location is within any polygon of a delivery hub
func (h *DeliveryHubHandler) isLocationInHub(location models.Location, hub models.DeliveryHub) bool {
	for _, polygon := range hub.Polygons {
		if h.isPointInPolygon(location.Lat, location.Lng, polygon) {
			return true
		}
	}
	return false
}

// epsilon for floating point comparisons
const epsilon = 1e-10

// isPointInPolygon uses the ray casting algorithm to determine if a point is inside a polygon
// lat is treated as y (vertical/north-south), lng as x (horizontal/east-west)
// Includes explicit boundary checks for on-edge and on-vertex cases,
// and handles degenerate polygons (zero area) by checking if point lies on the line segment.
func (h *DeliveryHubHandler) isPointInPolygon(lat, lng float64, polygon models.Polygon) bool {
	if len(polygon) < 3 {
		return false
	}

	// 1. Check if point is on any vertex
	for _, v := range polygon {
		if h.isPointOnVertex(lat, lng, v) {
			return true
		}
	}

	// 2. Check if point is on any edge
	for i := 0; i < len(polygon); i++ {
		j := (i + 1) % len(polygon)
		if h.isPointOnEdge(lat, lng, polygon[i], polygon[j]) {
			return true
		}
	}

	// 3. Check if polygon is degenerate (area ≈ 0) - treat as line segment
	if h.polygonArea(polygon) < epsilon {
		// For degenerate polygon, check if point lies on any segment
		for i := 0; i < len(polygon); i++ {
			j := (i + 1) % len(polygon)
			if h.isPointOnLineSegment(lat, lng, polygon[i], polygon[j]) {
				return true
			}
		}
		return false
	}

	// 4. Ray casting algorithm for interior check
	inside := false
	j := len(polygon) - 1

	for i := 0; i < len(polygon); i++ {
		pi := polygon[i]
		pj := polygon[j]

		// Check if the ray from the point (lat, lng) intersects with this edge
		// pi.Lat = yi, pi.Lng = xi, pj.Lat = yj, pj.Lng = xj
		// lat = y, lng = x
		if ((pi.Lat > lat) != (pj.Lat > lat)) &&
			(lng < (pj.Lng-pi.Lng)*(lat-pi.Lat)/(pj.Lat-pi.Lat)+pi.Lng) {
			inside = !inside
		}
		j = i
	}

	return inside
}

// isPointOnVertex checks if point (lat, lng) coincides with vertex v
func (h *DeliveryHubHandler) isPointOnVertex(lat, lng float64, v models.Coordinate) bool {
	return h.floatsEqual(lat, v.Lat) && h.floatsEqual(lng, v.Lng)
}

// isPointOnEdge checks if point (lat, lng) lies on the edge between v1 and v2
func (h *DeliveryHubHandler) isPointOnEdge(lat, lng float64, v1, v2 models.Coordinate) bool {
	// Check if point is collinear with the edge and within bounds
	if !h.isPointOnLineSegment(lat, lng, v1, v2) {
		return false
	}
	// Ensure it's strictly on the edge (not just collinear, but between endpoints)
	// Already handled by isPointOnLineSegment
	return true
}

// isPointOnLineSegment checks if point (lat, lng) lies on the line segment between v1 and v2
func (h *DeliveryHubHandler) isPointOnLineSegment(lat, lng float64, v1, v2 models.Coordinate) bool {
	// Calculate cross product to check collinearity
	cross := (lng-v1.Lng)*(v2.Lat-v1.Lat) - (lat-v1.Lat)*(v2.Lng-v1.Lng)
	if !h.floatsEqual(cross, 0) {
		return false
	}

	// Check if point is within the bounding box of the segment
	minLat := v1.Lat
	maxLat := v2.Lat
	minLng := v1.Lng
	maxLng := v2.Lng

	if v1.Lat > v2.Lat {
		minLat, maxLat = v2.Lat, v1.Lat
	}
	if v1.Lng > v2.Lng {
		minLng, maxLng = v2.Lng, v1.Lng
	}

	return (lat >= minLat-epsilon && lat <= maxLat+epsilon) &&
		(lng >= minLng-epsilon && lng <= maxLng+epsilon)
}

// polygonArea calculates the area of a polygon using the shoelace formula
// Returns 0 for degenerate (collinear) polygons
func (h *DeliveryHubHandler) polygonArea(polygon models.Polygon) float64 {
	n := len(polygon)
	if n < 3 {
		return 0
	}

	area := 0.0
	for i := 0; i < n; i++ {
		j := (i + 1) % n
		area += polygon[i].Lng * polygon[j].Lat
		area -= polygon[j].Lng * polygon[i].Lat
	}
	return area / 2.0
}

// floatsEqual compares two floats with epsilon tolerance
func (h *DeliveryHubHandler) floatsEqual(a, b float64) bool {
	return a == b || (a-b) < epsilon && (b-a) < epsilon
}

// BoundaryPolygon handles POST /boundary-polygon - compute convex hull of given points
func (h *DeliveryHubHandler) BoundaryPolygon(ctx context.Context, w http.ResponseWriter, r *http.Request) {
	var req models.BoundaryPolygonRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logRequest(ctx, "error", "Invalid request body", zap.Error(err))
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(errs.NewValidationError("Invalid JSON"))
		return
	}

	if len(req.Coordinates) < 3 {
		h.logRequest(ctx, "error", "Need at least 3 coordinates")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(errs.NewValidationError("At least 3 coordinates required"))
		return
	}

	h.logRequest(ctx, "info", "Computing boundary polygon", zap.Int("point_count", len(req.Coordinates)))

	// Compute convex hull
	vertices := h.convexHull(req.Coordinates)

	response := models.BoundaryPolygonResponse{
		Vertices: vertices,
		Count:    len(vertices),
	}

	h.logRequest(ctx, "info", "Boundary polygon computed", zap.Int("vertex_count", len(vertices)))

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// convexHull computes the convex hull of a set of 2D points using Andrew's monotone chain algorithm
// Returns vertices in counterclockwise order, starting from the bottom-left
func (h *DeliveryHubHandler) convexHull(points []models.Coordinate) []models.Coordinate {
	if len(points) < 3 {
		return points
	}

	// Make a copy to avoid modifying input
	pts := make([]models.Coordinate, len(points))
	copy(pts, points)

	// Sort points lexicographically (first by lng, then by lat)
	sort.Slice(pts, func(i, j int) bool {
		if pts[i].Lng != pts[j].Lng {
			return pts[i].Lng < pts[j].Lng
		}
		return pts[i].Lat < pts[j].Lat
	})

	// Remove duplicates
	unique := make([]models.Coordinate, 0, len(pts))
	for i := 0; i < len(pts); i++ {
		if i == 0 || !h.floatsEqual(pts[i].Lat, pts[i-1].Lat) || !h.floatsEqual(pts[i].Lng, pts[i-1].Lng) {
			unique = append(unique, pts[i])
		}
	}

	if len(unique) < 3 {
		return unique
	}

	// Build lower hull
	lower := make([]models.Coordinate, 0, len(unique))
	for _, p := range unique {
		for len(lower) >= 2 && h.cross(lower[len(lower)-2], lower[len(lower)-1], p) <= 0 {
			lower = lower[:len(lower)-1]
		}
		lower = append(lower, p)
	}

	// Build upper hull
	upper := make([]models.Coordinate, 0, len(unique))
	for i := len(unique) - 1; i >= 0; i-- {
		p := unique[i]
		for len(upper) >= 2 && h.cross(upper[len(upper)-2], upper[len(upper)-1], p) <= 0 {
			upper = upper[:len(upper)-1]
		}
		upper = append(upper, p)
	}

	// Concatenate lower and upper hulls (remove last point from each as they're duplicated)
	hull := make([]models.Coordinate, 0, len(lower)+len(upper)-2)
	hull = append(hull, lower[:len(lower)-1]...)
	hull = append(hull, upper[:len(upper)-1]...)

	return hull
}

// cross computes the 2D cross product of vectors OA and OB
// Returns positive for counterclockwise turn, negative for clockwise, 0 for collinear
func (h *DeliveryHubHandler) cross(o, a, b models.Coordinate) float64 {
	return (a.Lng-o.Lng)*(b.Lat-o.Lat) - (a.Lat-o.Lat)*(b.Lng-o.Lng)
}
