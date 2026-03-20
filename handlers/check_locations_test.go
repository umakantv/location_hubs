package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/umakantv/location-hubs/models"

	_ "github.com/mattn/go-sqlite3"
)

func TestCheckLocations(t *testing.T) {
	handler, db := createTestHandler(t)
	defer db.Close()

	// Insert a delivery hub with a polygon
	// Using a simple square polygon centered at origin for easier testing
	// lat is y (vertical), lng is x (horizontal)
	// Square: (0,0), (0,10), (10,10), (10,0), (0,0)
	polygonsJSON := `[[
		{"lat": 0, "lng": 0},
		{"lat": 0, "lng": 10},
		{"lat": 10, "lng": 10},
		{"lat": 10, "lng": 0},
		{"lat": 0, "lng": 0}
	]]`
	_, err := db.Exec(
		"INSERT INTO delivery_hubs (name, business_id, polygons, created_at, updated_at) VALUES (?, ?, ?, ?, ?)",
		"Test Hub", "biz-test", polygonsJSON, time.Now(), time.Now())
	if err != nil {
		t.Fatalf("Failed to insert test data: %v", err)
	}

	// Test: Location inside the polygon
	reqBody := models.CheckLocationsRequest{
		BusinessID: "biz-test",
		Locations: []models.Location{
			{ID: "loc_1", Lat: 5, Lng: 5},   // Inside (center)
			{ID: "loc_2", Lat: 15, Lng: 15}, // Outside
		},
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/check-locations", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	ctx := createContext("CheckLocations", "POST", "/check-locations")
	handler.CheckLocations(ctx, rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d: %s", http.StatusOK, rec.Code, rec.Body.String())
	}

	var results []models.LocationCheckResult
	if err := json.Unmarshal(rec.Body.Bytes(), &results); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if len(results) != 2 {
		t.Errorf("Expected 2 results, got %d", len(results))
	}

	// Check first location (inside polygon)
	if results[0].ID != "loc_1" {
		t.Errorf("Expected location ID loc_1, got %s", results[0].ID)
	}
	if !results[0].Found {
		t.Error("Expected loc_1 to be found in a hub")
	}
	if results[0].Hub == nil {
		t.Error("Expected loc_1 to have a hub")
	} else if results[0].Hub.Name != "Test Hub" {
		t.Errorf("Expected hub name Test Hub, got %s", results[0].Hub.Name)
	}

	// Check second location (outside polygon)
	if results[1].ID != "loc_2" {
		t.Errorf("Expected location ID loc_2, got %s", results[1].ID)
	}
	if results[1].Found {
		t.Error("Expected loc_2 to NOT be found in a hub")
	}
	if results[1].Hub != nil {
		t.Error("Expected loc_2 to have no hub")
	}
}

func TestCheckLocationsMultipleHubs(t *testing.T) {
	handler, db := createTestHandler(t)
	defer db.Close()

	// Insert first delivery hub - square from (0,0) to (10,10)
	polygonsJSON1 := `[[
		{"lat": 0, "lng": 0},
		{"lat": 0, "lng": 10},
		{"lat": 10, "lng": 10},
		{"lat": 10, "lng": 0},
		{"lat": 0, "lng": 0}
	]]`
	_, err := db.Exec(
		"INSERT INTO delivery_hubs (name, business_id, polygons, created_at, updated_at) VALUES (?, ?, ?, ?, ?)",
		"Hub A", "biz-multi", polygonsJSON1, time.Now(), time.Now())
	if err != nil {
		t.Fatalf("Failed to insert test data: %v", err)
	}

	// Insert second delivery hub - square from (20,20) to (30,30)
	polygonsJSON2 := `[[
		{"lat": 20, "lng": 20},
		{"lat": 20, "lng": 30},
		{"lat": 30, "lng": 30},
		{"lat": 30, "lng": 20},
		{"lat": 20, "lng": 20}
	]]`
	_, err = db.Exec(
		"INSERT INTO delivery_hubs (name, business_id, polygons, created_at, updated_at) VALUES (?, ?, ?, ?, ?)",
		"Hub B", "biz-multi", polygonsJSON2, time.Now(), time.Now())
	if err != nil {
		t.Fatalf("Failed to insert test data: %v", err)
	}

	// Test: Locations in different hubs
	reqBody := models.CheckLocationsRequest{
		BusinessID: "biz-multi",
		Locations: []models.Location{
			{ID: "loc_a", Lat: 5, Lng: 5},         // Inside Hub A
			{ID: "loc_b", Lat: 25, Lng: 25},       // Inside Hub B
			{ID: "loc_nowhere", Lat: 50, Lng: 50}, // Outside both
		},
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/check-locations", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	ctx := createContext("CheckLocations", "POST", "/check-locations")
	handler.CheckLocations(ctx, rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d: %s", http.StatusOK, rec.Code, rec.Body.String())
	}

	var results []models.LocationCheckResult
	if err := json.Unmarshal(rec.Body.Bytes(), &results); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if len(results) != 3 {
		t.Errorf("Expected 3 results, got %d", len(results))
	}

	// Hub A location
	if !results[0].Found || results[0].Hub == nil || results[0].Hub.Name != "Hub A" {
		t.Errorf("Expected loc_a to be in Hub A, got: %+v", results[0])
	}

	// Hub B location
	if !results[1].Found || results[1].Hub == nil || results[1].Hub.Name != "Hub B" {
		t.Errorf("Expected loc_b to be in Hub B, got: %+v", results[1])
	}

	// Nowhere location
	if results[2].Found || results[2].Hub != nil {
		t.Errorf("Expected loc_nowhere to not be found, got: %+v", results[2])
	}
}

func TestCheckLocationsMultiplePolygons(t *testing.T) {
	handler, db := createTestHandler(t)
	defer db.Close()

	// Insert a delivery hub with multiple polygons
	// Polygon 1: square (0,0) to (10,10)
	// Polygon 2: square (20,20) to (30,30)
	polygonsJSON := `[
		[
			{"lat": 0, "lng": 0},
			{"lat": 0, "lng": 10},
			{"lat": 10, "lng": 10},
			{"lat": 10, "lng": 0},
			{"lat": 0, "lng": 0}
		],
		[
			{"lat": 20, "lng": 20},
			{"lat": 20, "lng": 30},
			{"lat": 30, "lng": 30},
			{"lat": 30, "lng": 20},
			{"lat": 20, "lng": 20}
		]
	]`
	_, err := db.Exec(
		"INSERT INTO delivery_hubs (name, business_id, polygons, created_at, updated_at) VALUES (?, ?, ?, ?, ?)",
		"Multi-Polygon Hub", "biz-multi-poly", polygonsJSON, time.Now(), time.Now())
	if err != nil {
		t.Fatalf("Failed to insert test data: %v", err)
	}

	// Test: Locations in different polygons of the same hub
	reqBody := models.CheckLocationsRequest{
		BusinessID: "biz-multi-poly",
		Locations: []models.Location{
			{ID: "loc_1", Lat: 5, Lng: 5},   // Inside first polygon
			{ID: "loc_2", Lat: 25, Lng: 25}, // Inside second polygon
		},
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/check-locations", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	ctx := createContext("CheckLocations", "POST", "/check-locations")
	handler.CheckLocations(ctx, rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d: %s", http.StatusOK, rec.Code, rec.Body.String())
	}

	var results []models.LocationCheckResult
	if err := json.Unmarshal(rec.Body.Bytes(), &results); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	// Both locations should be found in the same hub
	if !results[0].Found || results[0].Hub == nil || results[0].Hub.Name != "Multi-Polygon Hub" {
		t.Errorf("Expected loc_1 to be found in Multi-Polygon Hub, got: %+v", results[0])
	}
	if !results[1].Found || results[1].Hub == nil || results[1].Hub.Name != "Multi-Polygon Hub" {
		t.Errorf("Expected loc_2 to be found in Multi-Polygon Hub, got: %+v", results[1])
	}
}

func TestCheckLocationsNoHubs(t *testing.T) {
	handler, db := createTestHandler(t)
	defer db.Close()

	// No hubs inserted for this business
	reqBody := models.CheckLocationsRequest{
		BusinessID: "biz-empty",
		Locations: []models.Location{
			{ID: "loc_1", Lat: 37.7749, Lng: -122.4194},
		},
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/check-locations", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	ctx := createContext("CheckLocations", "POST", "/check-locations")
	handler.CheckLocations(ctx, rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d: %s", http.StatusOK, rec.Code, rec.Body.String())
	}

	var results []models.LocationCheckResult
	if err := json.Unmarshal(rec.Body.Bytes(), &results); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if len(results) != 1 {
		t.Errorf("Expected 1 result, got %d", len(results))
	}

	if results[0].Found || results[0].Hub != nil {
		t.Error("Expected location to not be found when no hubs exist")
	}
}

func TestCheckLocationsMissingBusinessID(t *testing.T) {
	handler, db := createTestHandler(t)
	defer db.Close()

	reqBody := models.CheckLocationsRequest{
		BusinessID: "",
		Locations: []models.Location{
			{ID: "loc_1", Lat: 37.7749, Lng: -122.4194},
		},
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/check-locations", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	ctx := createContext("CheckLocations", "POST", "/check-locations")
	handler.CheckLocations(ctx, rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestCheckLocationsMissingLocations(t *testing.T) {
	handler, db := createTestHandler(t)
	defer db.Close()

	reqBody := models.CheckLocationsRequest{
		BusinessID: "biz-123",
		Locations:  []models.Location{},
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/check-locations", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	ctx := createContext("CheckLocations", "POST", "/check-locations")
	handler.CheckLocations(ctx, rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestCheckLocationsInvalidJSON(t *testing.T) {
	handler, db := createTestHandler(t)
	defer db.Close()

	req := httptest.NewRequest(http.MethodPost, "/check-locations", bytes.NewReader([]byte("invalid json")))
	rec := httptest.NewRecorder()

	ctx := createContext("CheckLocations", "POST", "/check-locations")
	handler.CheckLocations(ctx, rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestCheckLocationsMissingLocationID(t *testing.T) {
	handler, db := createTestHandler(t)
	defer db.Close()

	reqBody := models.CheckLocationsRequest{
		BusinessID: "biz-123",
		Locations: []models.Location{
			{ID: "", Lat: 37.7749, Lng: -122.4194},
		},
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/check-locations", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	ctx := createContext("CheckLocations", "POST", "/check-locations")
	handler.CheckLocations(ctx, rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestCheckLocationsMixedResults(t *testing.T) {
	handler, db := createTestHandler(t)
	defer db.Close()

	// Insert a hub covering area (0,0) to (10,10)
	polygonsJSON := `[[
		{"lat": 0, "lng": 0},
		{"lat": 0, "lng": 10},
		{"lat": 10, "lng": 10},
		{"lat": 10, "lng": 0},
		{"lat": 0, "lng": 0}
	]]`
	_, err := db.Exec(
		"INSERT INTO delivery_hubs (name, business_id, polygons, created_at, updated_at) VALUES (?, ?, ?, ?, ?)",
		"Mixed Hub", "biz-mixed", polygonsJSON, time.Now(), time.Now())
	if err != nil {
		t.Fatalf("Failed to insert test data: %v", err)
	}

	// Multiple locations with some inside and some outside
	reqBody := models.CheckLocationsRequest{
		BusinessID: "biz-mixed",
		Locations: []models.Location{
			{ID: "inside_1", Lat: 5, Lng: 5},
			{ID: "inside_2", Lat: 1, Lng: 1},
			{ID: "outside_1", Lat: 50, Lng: 50},
			{ID: "outside_2", Lat: -10, Lng: -10},
			{ID: "on_edge", Lat: 0, Lng: 5},
		},
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/check-locations", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	ctx := createContext("CheckLocations", "POST", "/check-locations")
	handler.CheckLocations(ctx, rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d: %s", http.StatusOK, rec.Code, rec.Body.String())
	}

	var results []models.LocationCheckResult
	if err := json.Unmarshal(rec.Body.Bytes(), &results); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if len(results) != 5 {
		t.Errorf("Expected 5 results, got %d", len(results))
	}

	// Check that all results have correct ID, lat, lng preserved
	for i, loc := range reqBody.Locations {
		if results[i].ID != loc.ID {
			t.Errorf("Result %d: expected ID %s, got %s", i, loc.ID, results[i].ID)
		}
		if results[i].Lat != loc.Lat {
			t.Errorf("Result %d: expected Lat %f, got %f", i, loc.Lat, results[i].Lat)
		}
		if results[i].Lng != loc.Lng {
			t.Errorf("Result %d: expected Lng %f, got %f", i, loc.Lng, results[i].Lng)
		}
	}

	// Inside locations should be found
	if !results[0].Found || results[0].Hub == nil {
		t.Error("inside_1 should be found")
	}
	if !results[1].Found || results[1].Hub == nil {
		t.Error("inside_2 should be found")
	}

	// Outside locations should not be found
	if results[2].Found || results[2].Hub != nil {
		t.Error("outside_1 should not be found")
	}
	if results[3].Found || results[3].Hub != nil {
		t.Error("outside_2 should not be found")
	}

	// On edge might be found or not (depends on algorithm), just verify no panic
}

func TestIsPointInPolygon(t *testing.T) {
	handler, _ := createTestHandler(t)

	// Square polygon: (lat=0,lng=0), (lat=0,lng=10), (lat=10,lng=10), (lat=10,lng=0), (lat=0,lng=0)
	// lat is y (vertical), lng is x (horizontal)
	polygon := models.Polygon{
		{Lat: 0, Lng: 0},   // bottom-left
		{Lat: 0, Lng: 10},  // bottom-right
		{Lat: 10, Lng: 10}, // top-right
		{Lat: 10, Lng: 0},  // top-left
		{Lat: 0, Lng: 0},   // close
	}

	tests := []struct {
		name     string
		lat      float64 // y coordinate
		lng      float64 // x coordinate
		expected bool
	}{
		{"center", 5, 5, true},
		{"corner", 0, 0, true},
		{"edge", 0, 5, true},
		{"outside", 15, 15, false},
		{"far outside", 100, 100, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := handler.isPointInPolygon(tt.lat, tt.lng, polygon)
			if result != tt.expected {
				t.Errorf("isPointInPolygon(lat=%f, lng=%f) = %v, expected %v", tt.lat, tt.lng, result, tt.expected)
			}
		})
	}
}

func TestIsPointInPolygonTriangle(t *testing.T) {
	handler, _ := createTestHandler(t)

	// Triangle polygon with lat as y, lng as x
	polygon := models.Polygon{
		{Lat: 0, Lng: 0},  // bottom-left
		{Lat: 5, Lng: 10}, // top
		{Lat: 10, Lng: 0}, // bottom-right
		{Lat: 0, Lng: 0},  // close
	}

	// Point inside triangle (lat=2, lng=2)
	if !handler.isPointInPolygon(2, 2, polygon) {
		t.Error("Expected point (lat=2,lng=2) to be inside triangle")
	}

	// Point outside triangle (lat=10, lng=10)
	if handler.isPointInPolygon(10, 10, polygon) {
		t.Error("Expected point (lat=10,lng=10) to be outside triangle")
	}
}

func TestIsPointInPolygonEmpty(t *testing.T) {
	handler, _ := createTestHandler(t)

	// Empty polygon
	emptyPolygon := models.Polygon{}
	if handler.isPointInPolygon(5, 5, emptyPolygon) {
		t.Error("Expected point to be outside empty polygon")
	}

	// Polygon with only 2 points (line)
	linePolygon := models.Polygon{
		{Lat: 0, Lng: 0},
		{Lat: 10, Lng: 10},
	}
	if handler.isPointInPolygon(5, 5, linePolygon) {
		t.Error("Expected point to be outside line polygon")
	}
}

func TestIsPointInPolygonOnVertex(t *testing.T) {
	handler, _ := createTestHandler(t)

	// Square polygon: (0,0), (0,10), (10,10), (10,0), (0,0)
	polygon := models.Polygon{
		{Lat: 0, Lng: 0},
		{Lat: 0, Lng: 10},
		{Lat: 10, Lng: 10},
		{Lat: 10, Lng: 0},
		{Lat: 0, Lng: 0},
	}

	tests := []struct {
		name     string
		lat      float64
		lng      float64
		expected bool
	}{
		{"vertex_0_0", 0, 0, true},
		{"vertex_0_10", 0, 10, true},
		{"vertex_10_10", 10, 10, true},
		{"vertex_10_0", 10, 0, true},
		{"slightly_off_vertex", 0.0001, 0.0001, true}, // within epsilon
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := handler.isPointInPolygon(tt.lat, tt.lng, polygon)
			if result != tt.expected {
				t.Errorf("isPointInPolygon(lat=%f, lng=%f) = %v, expected %v", tt.lat, tt.lng, result, tt.expected)
			}
		})
	}
}

func TestIsPointInPolygonOnEdge(t *testing.T) {
	handler, _ := createTestHandler(t)

	// Square polygon: (0,0), (0,10), (10,10), (10,0), (0,0)
	polygon := models.Polygon{
		{Lat: 0, Lng: 0},
		{Lat: 0, Lng: 10},
		{Lat: 10, Lng: 10},
		{Lat: 10, Lng: 0},
		{Lat: 0, Lng: 0},
	}

	tests := []struct {
		name     string
		lat      float64
		lng      float64
		expected bool
	}{
		{"midpoint_bottom_edge", 0, 5, true},
		{"midpoint_right_edge", 5, 10, true},
		{"midpoint_top_edge", 10, 5, true},
		{"midpoint_left_edge", 5, 0, true},
		{"quarter_bottom_edge", 0, 2.5, true},
		{"quarter_right_edge", 2.5, 10, true},
		{"just_inside_bottom", 0.001, 5, true}, // just inside, should be true via ray casting
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := handler.isPointInPolygon(tt.lat, tt.lng, polygon)
			if result != tt.expected {
				t.Errorf("isPointInPolygon(lat=%f, lng=%f) = %v, expected %v", tt.lat, tt.lng, result, tt.expected)
			}
		})
	}
}

func TestIsPointInPolygonDegenerate(t *testing.T) {
	handler, _ := createTestHandler(t)

	// Degenerate polygon: all points on a line (collinear)
	// (0,0), (5,0), (10,0) - horizontal line at lat=0
	degeneratePolygon := models.Polygon{
		{Lat: 0, Lng: 0},
		{Lat: 0, Lng: 5},
		{Lat: 0, Lng: 10},
		{Lat: 0, Lng: 0},
	}

	tests := []struct {
		name     string
		lat      float64
		lng      float64
		expected bool
	}{
		{"on_line_segment", 0, 5, true},
		{"on_line_endpoint", 0, 0, true},
		{"on_line_other_endpoint", 0, 10, true},
		{"off_line", 1, 5, false},
		{"off_line_far", 10, 5, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := handler.isPointInPolygon(tt.lat, tt.lng, degeneratePolygon)
			if result != tt.expected {
				t.Errorf("isPointInPolygon(lat=%f, lng=%f) = %v, expected %v", tt.lat, tt.lng, result, tt.expected)
			}
		})
	}
}

func TestIsPointInPolygonDegenerateVertical(t *testing.T) {
	handler, _ := createTestHandler(t)

	// Degenerate polygon: vertical line at lng=0
	degeneratePolygon := models.Polygon{
		{Lat: 0, Lng: 0},
		{Lat: 5, Lng: 0},
		{Lat: 10, Lng: 0},
		{Lat: 0, Lng: 0},
	}

	tests := []struct {
		name     string
		lat      float64
		lng      float64
		expected bool
	}{
		{"on_vertical_line", 5, 0, true},
		{"on_vertical_endpoint", 0, 0, true},
		{"on_vertical_other_endpoint", 10, 0, true},
		{"off_vertical_line", 5, 1, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := handler.isPointInPolygon(tt.lat, tt.lng, degeneratePolygon)
			if result != tt.expected {
				t.Errorf("isPointInPolygon(lat=%f, lng=%f) = %v, expected %v", tt.lat, tt.lng, result, tt.expected)
			}
		})
	}
}

func TestIsPointInPolygonDiagonal(t *testing.T) {
	handler, _ := createTestHandler(t)

	// Diagonal line polygon (degenerate)
	degeneratePolygon := models.Polygon{
		{Lat: 0, Lng: 0},
		{Lat: 5, Lng: 5},
		{Lat: 10, Lng: 10},
		{Lat: 0, Lng: 0},
	}

	tests := []struct {
		name     string
		lat      float64
		lng      float64
		expected bool
	}{
		{"on_diagonal", 5, 5, true},
		{"on_diagonal_mid", 2.5, 2.5, true},
		{"off_diagonal", 5, 6, false},
		{"off_diagonal_other", 3, 4, false}, // not on y=x line
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := handler.isPointInPolygon(tt.lat, tt.lng, degeneratePolygon)
			if result != tt.expected {
				t.Errorf("isPointInPolygon(lat=%f, lng=%f) = %v, expected %v", tt.lat, tt.lng, result, tt.expected)
			}
		})
	}
}

func TestIsPointInPolygonInterior(t *testing.T) {
	handler, _ := createTestHandler(t)

	// Square polygon: (0,0), (0,10), (10,10), (10,0), (0,0)
	polygon := models.Polygon{
		{Lat: 0, Lng: 0},
		{Lat: 0, Lng: 10},
		{Lat: 10, Lng: 10},
		{Lat: 10, Lng: 0},
		{Lat: 0, Lng: 0},
	}

	tests := []struct {
		name     string
		lat      float64
		lng      float64
		expected bool
	}{
		{"center", 5, 5, true},
		{"near_center", 4.9, 5.1, true},
		{"close_to_edge_but_inside", 0.001, 5, true},
		{"close_to_corner_but_inside", 0.001, 0.001, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := handler.isPointInPolygon(tt.lat, tt.lng, polygon)
			if result != tt.expected {
				t.Errorf("isPointInPolygon(lat=%f, lng=%f) = %v, expected %v", tt.lat, tt.lng, result, tt.expected)
			}
		})
	}
}

func TestIsPointInPolygonExterior(t *testing.T) {
	handler, _ := createTestHandler(t)

	// Square polygon: (0,0), (0,10), (10,10), (10,0), (0,0)
	polygon := models.Polygon{
		{Lat: 0, Lng: 0},
		{Lat: 0, Lng: 10},
		{Lat: 10, Lng: 10},
		{Lat: 10, Lng: 0},
		{Lat: 0, Lng: 0},
	}

	tests := []struct {
		name     string
		lat      float64
		lng      float64
		expected bool
	}{
		{"above_square", 15, 5, false},
		{"below_square", -5, 5, false},
		{"left_of_square", 5, -5, false},
		{"right_of_square", 5, 15, false},
		{"diagonal_outside", 15, 15, false},
		{"far_away", 100, 100, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := handler.isPointInPolygon(tt.lat, tt.lng, polygon)
			if result != tt.expected {
				t.Errorf("isPointInPolygon(lat=%f, lng=%f) = %v, expected %v", tt.lat, tt.lng, result, tt.expected)
			}
		})
	}
}

func TestIsPointInPolygonConcave(t *testing.T) {
	handler, _ := createTestHandler(t)

	// Concave polygon (L-shape)
	// Points: (0,0), (0,10), (5,10), (5,5), (10,5), (10,0), (0,0)
	polygon := models.Polygon{
		{Lat: 0, Lng: 0},
		{Lat: 0, Lng: 10},
		{Lat: 5, Lng: 10},
		{Lat: 5, Lng: 5},
		{Lat: 10, Lng: 5},
		{Lat: 10, Lng: 0},
		{Lat: 0, Lng: 0},
	}

	tests := []struct {
		name     string
		lat      float64
		lng      float64
		expected bool
	}{
		{"in_bottom_part", 2, 2, true},
		{"in_left_part", 2, 8, true},
		{"in_concave_cutout", 7, 7, false}, // in the cutout area
		{"on_concave_corner", 5, 5, true},  // vertex
		{"on_edge_inside_concave", 7, 5, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := handler.isPointInPolygon(tt.lat, tt.lng, polygon)
			if result != tt.expected {
				t.Errorf("isPointInPolygon(lat=%f, lng=%f) = %v, expected %v", tt.lat, tt.lng, result, tt.expected)
			}
		})
	}
}

func TestIsPointInPolygonFloatingPointTolerance(t *testing.T) {
	handler, _ := createTestHandler(t)

	// Polygon with high precision coordinates
	polygon := models.Polygon{
		{Lat: 0.0, Lng: 0.0},
		{Lat: 0.0, Lng: 1.0},
		{Lat: 1.0, Lng: 1.0},
		{Lat: 1.0, Lng: 0.0},
		{Lat: 0.0, Lng: 0.0},
	}

	// Test near-zero epsilon behavior
	tests := []struct {
		name     string
		lat      float64
		lng      float64
		expected bool
	}{
		{"exact_vertex", 0.0, 0.0, true},
		{"tiny_offset_vertex", 1e-15, 1e-15, true},
		{"exact_edge_midpoint", 0.0, 0.5, true},
		{"tiny_offset_edge", 1e-15, 0.5, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := handler.isPointInPolygon(tt.lat, tt.lng, polygon)
			if result != tt.expected {
				t.Errorf("isPointInPolygon(lat=%f, lng=%f) = %v, expected %v", tt.lat, tt.lng, result, tt.expected)
			}
		})
	}
}

func TestPolygonArea(t *testing.T) {
	handler, _ := createTestHandler(t)

	tests := []struct {
		name       string
		polygon    models.Polygon
		expectZero bool
	}{
		{
			"square_area_nonzero",
			models.Polygon{
				{Lat: 0, Lng: 0},
				{Lat: 0, Lng: 10},
				{Lat: 10, Lng: 10},
				{Lat: 10, Lng: 0},
				{Lat: 0, Lng: 0},
			},
			false,
		},
		{
			"degenerate_collinear",
			models.Polygon{
				{Lat: 0, Lng: 0},
				{Lat: 0, Lng: 5},
				{Lat: 0, Lng: 10},
				{Lat: 0, Lng: 0},
			},
			true,
		},
		{
			"tiny_polygon",
			models.Polygon{
				{Lat: 0, Lng: 0},
				{Lat: 0, Lng: 0.001},
				{Lat: 0.001, Lng: 0.001},
				{Lat: 0.001, Lng: 0},
				{Lat: 0, Lng: 0},
			},
			false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			area := handler.polygonArea(tt.polygon)
			isZero := area < epsilon
			if isZero != tt.expectZero {
				t.Errorf("polygonArea() = %f, expectZero=%v", area, tt.expectZero)
			}
		})
	}
}

func TestIsPointOnLineSegment(t *testing.T) {
	handler, _ := createTestHandler(t)

	// Horizontal segment from (0,0) to (0,10)
	v1 := models.Coordinate{Lat: 0, Lng: 0}
	v2 := models.Coordinate{Lat: 0, Lng: 10}

	tests := []struct {
		name     string
		lat      float64
		lng      float64
		expected bool
	}{
		{"on_segment_midpoint", 0, 5, true},
		{"on_segment_start", 0, 0, true},
		{"on_segment_end", 0, 10, true},
		{"on_segment_quarter", 0, 2.5, true},
		{"off_segment_above", 1, 5, false},
		{"off_segment_below", -1, 5, false},
		{"off_segment_before", 0, -1, false},
		{"off_segment_after", 0, 11, false},
		{"off_segment_diagonal", 1, 1, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := handler.isPointOnLineSegment(tt.lat, tt.lng, v1, v2)
			if result != tt.expected {
				t.Errorf("isPointOnLineSegment(lat=%f, lng=%f) = %v, expected %v", tt.lat, tt.lng, result, tt.expected)
			}
		})
	}
}

func TestIsPointOnLineSegmentVertical(t *testing.T) {
	handler, _ := createTestHandler(t)

	// Vertical segment from (0,0) to (10,0)
	v1 := models.Coordinate{Lat: 0, Lng: 0}
	v2 := models.Coordinate{Lat: 10, Lng: 0}

	tests := []struct {
		name     string
		lat      float64
		lng      float64
		expected bool
	}{
		{"on_vertical_mid", 5, 0, true},
		{"on_vertical_start", 0, 0, true},
		{"on_vertical_end", 10, 0, true},
		{"off_vertical_right", 5, 1, false},
		{"off_vertical_left", 5, -1, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := handler.isPointOnLineSegment(tt.lat, tt.lng, v1, v2)
			if result != tt.expected {
				t.Errorf("isPointOnLineSegment(lat=%f, lng=%f) = %v, expected %v", tt.lat, tt.lng, result, tt.expected)
			}
		})
	}
}
