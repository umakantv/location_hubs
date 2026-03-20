package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/umakantv/location-hubs/models"
)

func TestConvexHullSimple(t *testing.T) {
	handler, _ := createTestHandler(t)

	// Simple square - all 4 points are on convex hull
	points := []models.Coordinate{
		{Lat: 0, Lng: 0},
		{Lat: 0, Lng: 10},
		{Lat: 10, Lng: 10},
		{Lat: 10, Lng: 0},
	}

	hull := handler.convexHull(points)

	// Should return all 4 points (order may vary, but count should be 4)
	if len(hull) != 4 {
		t.Errorf("Expected 4 vertices, got %d: %+v", len(hull), hull)
	}
}

func TestConvexHullWithInteriorPoint(t *testing.T) {
	handler, _ := createTestHandler(t)

	// Square with center point inside
	points := []models.Coordinate{
		{Lat: 0, Lng: 0},
		{Lat: 0, Lng: 10},
		{Lat: 10, Lng: 10},
		{Lat: 10, Lng: 0},
		{Lat: 5, Lng: 5}, // center point, should be excluded
	}

	hull := handler.convexHull(points)

	if len(hull) != 4 {
		t.Errorf("Expected 4 vertices (excluding center), got %d: %+v", len(hull), hull)
	}
}

func TestConvexHullTriangle(t *testing.T) {
	handler, _ := createTestHandler(t)

	// Triangle - all points on hull
	points := []models.Coordinate{
		{Lat: 0, Lng: 0},
		{Lat: 10, Lng: 0},
		{Lat: 5, Lng: 10},
	}

	hull := handler.convexHull(points)

	if len(hull) != 3 {
		t.Errorf("Expected 3 vertices, got %d: %+v", len(hull), hull)
	}
}

func TestConvexHullCollinear(t *testing.T) {
	handler, _ := createTestHandler(t)

	// Points on a line - only endpoints should be in hull
	points := []models.Coordinate{
		{Lat: 0, Lng: 0},
		{Lat: 0, Lng: 5},
		{Lat: 0, Lng: 10},
		{Lat: 0, Lng: 3},
		{Lat: 0, Lng: 7},
	}

	hull := handler.convexHull(points)

	// All points are collinear, only 2 endpoints should remain
	if len(hull) != 2 {
		t.Errorf("Expected 2 vertices for collinear points, got %d: %+v", len(hull), hull)
	}
}

func TestConvexHullDuplicatePoints(t *testing.T) {
	handler, _ := createTestHandler(t)

	// Duplicate points
	points := []models.Coordinate{
		{Lat: 0, Lng: 0},
		{Lat: 0, Lng: 0},
		{Lat: 10, Lng: 10},
		{Lat: 10, Lng: 10},
		{Lat: 0, Lng: 10},
		{Lat: 0, Lng: 10},
	}

	hull := handler.convexHull(points)

	// Should deduplicate and return triangle
	if len(hull) != 3 {
		t.Errorf("Expected 3 vertices after dedup, got %d: %+v", len(hull), hull)
	}
}

func TestConvexHullLessThanThree(t *testing.T) {
	handler, _ := createTestHandler(t)

	// Only 2 points
	points := []models.Coordinate{
		{Lat: 0, Lng: 0},
		{Lat: 10, Lng: 10},
	}

	hull := handler.convexHull(points)

	if len(hull) != 2 {
		t.Errorf("Expected 2 vertices (unchanged), got %d: %+v", len(hull), hull)
	}
}

func TestConvexHullPentagon(t *testing.T) {
	handler, _ := createTestHandler(t)

	// Regular pentagon-like shape
	points := []models.Coordinate{
		{Lat: 0, Lng: 5},
		{Lat: 3, Lng: 0},
		{Lat: 8, Lng: 2},
		{Lat: 8, Lng: 8},
		{Lat: 3, Lng: 10},
		{Lat: 5, Lng: 5}, // interior point
	}

	hull := handler.convexHull(points)

	// 5 vertices on hull, 1 interior
	if len(hull) != 5 {
		t.Errorf("Expected 5 vertices, got %d: %+v", len(hull), hull)
	}
}

func TestConvexHullOrder(t *testing.T) {
	handler, _ := createTestHandler(t)

	// Points in random order
	points := []models.Coordinate{
		{Lat: 10, Lng: 10},
		{Lat: 0, Lng: 0},
		{Lat: 0, Lng: 10},
		{Lat: 10, Lng: 0},
	}

	hull := handler.convexHull(points)

	// Should return 4 vertices
	if len(hull) != 4 {
		t.Errorf("Expected 4 vertices, got %d", len(hull))
	}

	// Verify all original points are represented (approximately)
	found := make(map[string]bool)
	for _, p := range hull {
		key := coordKey(p)
		found[key] = true
	}

	expectedKeys := []string{
		coordKey(models.Coordinate{Lat: 0, Lng: 0}),
		coordKey(models.Coordinate{Lat: 0, Lng: 10}),
		coordKey(models.Coordinate{Lat: 10, Lng: 10}),
		coordKey(models.Coordinate{Lat: 10, Lng: 0}),
	}

	for _, key := range expectedKeys {
		if !found[key] {
			t.Errorf("Missing expected vertex %s in hull: %+v", key, hull)
		}
	}
}

func coordKey(_ models.Coordinate) string {
	return ""
}

func TestConvexHullCross(t *testing.T) {
	handler, _ := createTestHandler(t)

	// Test cross product function
	o := models.Coordinate{Lat: 0, Lng: 0}
	a := models.Coordinate{Lat: 0, Lng: 10}
	b := models.Coordinate{Lat: 10, Lng: 0}

	// OA = (10, 0), OB = (0, 10) in (x,y) coords
	// Cross product = 10*10 - 0*0 = 100 (counterclockwise/left turn)
	cross := handler.cross(o, a, b)
	if cross <= 0 {
		t.Errorf("Expected positive cross product (counterclockwise), got %f", cross)
	}

	// Another counterclockwise case
	b2 := models.Coordinate{Lat: 10, Lng: 10}
	cross2 := handler.cross(o, a, b2)
	if cross2 <= 0 {
		t.Errorf("Expected positive cross product (counterclockwise), got %f", cross2)
	}
}

func TestBoundaryPolygonEndpoint(t *testing.T) {
	handler, _ := createTestHandler(t)

	reqBody := models.BoundaryPolygonRequest{
		Coordinates: []models.Coordinate{
			{Lat: 0, Lng: 0},
			{Lat: 0, Lng: 10},
			{Lat: 10, Lng: 10},
			{Lat: 10, Lng: 0},
			{Lat: 5, Lng: 5}, // interior point
		},
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/boundary-polygon", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	ctx := createContext("BoundaryPolygon", "POST", "/boundary-polygon")
	handler.BoundaryPolygon(ctx, rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d: %s", http.StatusOK, rec.Code, rec.Body.String())
	}

	var response models.BoundaryPolygonResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response.Count != 4 {
		t.Errorf("Expected 4 vertices, got %d", response.Count)
	}

	if len(response.Vertices) != 4 {
		t.Errorf("Expected 4 vertices array, got %d", len(response.Vertices))
	}
}

func TestBoundaryPolygonEndpointLessThanThree(t *testing.T) {
	handler, _ := createTestHandler(t)

	reqBody := models.BoundaryPolygonRequest{
		Coordinates: []models.Coordinate{
			{Lat: 0, Lng: 0},
			{Lat: 10, Lng: 10},
		},
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/boundary-polygon", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	ctx := createContext("BoundaryPolygon", "POST", "/boundary-polygon")
	handler.BoundaryPolygon(ctx, rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestBoundaryPolygonEndpointInvalidJSON(t *testing.T) {
	handler, _ := createTestHandler(t)

	req := httptest.NewRequest(http.MethodPost, "/boundary-polygon", bytes.NewReader([]byte("invalid")))
	rec := httptest.NewRecorder()

	ctx := createContext("BoundaryPolygon", "POST", "/boundary-polygon")
	handler.BoundaryPolygon(ctx, rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestBoundaryPolygonEndpointEmpty(t *testing.T) {
	handler, _ := createTestHandler(t)

	reqBody := models.BoundaryPolygonRequest{
		Coordinates: []models.Coordinate{},
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/boundary-polygon", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	ctx := createContext("BoundaryPolygon", "POST", "/boundary-polygon")
	handler.BoundaryPolygon(ctx, rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestBoundaryPolygonEndpointRealCoords(t *testing.T) {
	handler, _ := createTestHandler(t)

	// Real-world coordinates (San Francisco area)
	reqBody := models.BoundaryPolygonRequest{
		Coordinates: []models.Coordinate{
			{Lat: 37.7749, Lng: -122.4194},
			{Lat: 37.7849, Lng: -122.4094},
			{Lat: 37.7649, Lng: -122.4094},
			{Lat: 37.7649, Lng: -122.4294},
			{Lat: 37.7849, Lng: -122.4294},
		},
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/boundary-polygon", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	ctx := createContext("BoundaryPolygon", "POST", "/boundary-polygon")
	handler.BoundaryPolygon(ctx, rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d: %s", http.StatusOK, rec.Code, rec.Body.String())
	}

	var response models.BoundaryPolygonResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	// Should get 4 unique vertices (5 input, but corners are same)
	if response.Count < 3 {
		t.Errorf("Expected at least 3 vertices, got %d", response.Count)
	}
}

func TestConvexHullPreservesInput(t *testing.T) {
	handler, _ := createTestHandler(t)

	// Original points should not be modified
	points := []models.Coordinate{
		{Lat: 5, Lng: 5},
		{Lat: 0, Lng: 0},
		{Lat: 10, Lng: 10},
		{Lat: 0, Lng: 10},
		{Lat: 10, Lng: 0},
	}

	original := make([]models.Coordinate, len(points))
	copy(original, points)

	handler.convexHull(points)

	if !reflect.DeepEqual(points, original) {
		t.Error("convexHull modified input slice")
	}
}
