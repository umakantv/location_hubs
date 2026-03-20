package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/umakantv/location-hubs/models"

	"github.com/gorilla/mux"
	"github.com/jmoiron/sqlx"
	_ "github.com/mattn/go-sqlite3"
	"github.com/umakantv/go-utils/cache"
	"github.com/umakantv/go-utils/logger"
)

func TestMain(m *testing.M) {
	// Initialize logger for tests
	logger.Init(logger.LoggerConfig{
		CallerKey:  "file",
		TimeKey:    "timestamp",
		CallerSkip: 1,
	})
	os.Exit(m.Run())
}

// setupTestDB creates an in-memory SQLite database for testing
func setupTestDB(t *testing.T) *sqlx.DB {
	db, err := sqlx.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("Failed to open test database: %v", err)
	}

	// Create delivery_hubs table
	schema := `
		CREATE TABLE delivery_hubs (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			business_id TEXT NOT NULL,
			polygons TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)
	`
	if _, err := db.Exec(schema); err != nil {
		t.Fatalf("Failed to create table: %v", err)
	}

	return db
}

// setupTestCache creates a memory cache for testing
func setupTestCache(t *testing.T) cache.Cache {
	c, err := cache.New(cache.Config{Type: "memory"})
	if err != nil {
		t.Fatalf("Failed to create test cache: %v", err)
	}
	return c
}

// createTestHandler creates a DeliveryHubHandler with test dependencies
func createTestHandler(t *testing.T) (*DeliveryHubHandler, *sqlx.DB) {
	db := setupTestDB(t)
	c := setupTestCache(t)
	return NewDeliveryHubHandler(db, c), db
}

// createContext creates a context with route information for handler testing
func createContext(routeName, method, path string) context.Context {
	ctx := context.Background()
	ctx = context.WithValue(ctx, "route_name", routeName)
	ctx = context.WithValue(ctx, "route_method", method)
	ctx = context.WithValue(ctx, "route_path", path)
	return ctx
}

func TestCreateDeliveryHub(t *testing.T) {
	handler, db := createTestHandler(t)
	defer db.Close()

	// Create a delivery hub request
	reqBody := models.CreateDeliveryHubRequest{
		Name:       "Test Hub",
		BusinessID: "biz-123",
		Polygons: models.Polygons{
			{
				{Lat: 37.7749, Lng: -122.4194},
				{Lat: 37.7849, Lng: -122.4094},
				{Lat: 37.7649, Lng: -122.4294},
				{Lat: 37.7749, Lng: -122.4194},
			},
		},
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/delivery-hubs", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	ctx := createContext("CreateDeliveryHub", "POST", "/delivery-hubs")
	handler.CreateDeliveryHub(ctx, rec, req)

	// Check response
	if rec.Code != http.StatusCreated {
		t.Errorf("Expected status %d, got %d", http.StatusCreated, rec.Code)
	}

	var response models.DeliveryHub
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response.Name != reqBody.Name {
		t.Errorf("Expected name %s, got %s", reqBody.Name, response.Name)
	}
	if response.BusinessID != reqBody.BusinessID {
		t.Errorf("Expected business_id %s, got %s", reqBody.BusinessID, response.BusinessID)
	}
	if response.ID == 0 {
		t.Error("Expected ID to be set")
	}
}

func TestCreateDeliveryHubInvalidRequest(t *testing.T) {
	handler, db := createTestHandler(t)
	defer db.Close()

	// Test missing name
	reqBody := map[string]interface{}{
		"business_id": "biz-123",
		"polygons":    []interface{}{},
	}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/delivery-hubs", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	ctx := createContext("CreateDeliveryHub", "POST", "/delivery-hubs")
	handler.CreateDeliveryHub(ctx, rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestCreateDeliveryHubMissingPolygons(t *testing.T) {
	handler, db := createTestHandler(t)
	defer db.Close()

	// Test missing polygons
	reqBody := map[string]interface{}{
		"name":        "Test Hub",
		"business_id": "biz-123",
	}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/delivery-hubs", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	ctx := createContext("CreateDeliveryHub", "POST", "/delivery-hubs")
	handler.CreateDeliveryHub(ctx, rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestGetDeliveryHub(t *testing.T) {
	handler, db := createTestHandler(t)
	defer db.Close()

	// First create a delivery hub
	polygonsJSON := `[[{"lat": 37.7749, "lng": -122.4194}, {"lat": 37.7849, "lng": -122.4094}]]`
	result, err := db.Exec(
		"INSERT INTO delivery_hubs (name, business_id, polygons, created_at, updated_at) VALUES (?, ?, ?, ?, ?)",
		"Test Hub", "biz-123", polygonsJSON, time.Now(), time.Now())
	if err != nil {
		t.Fatalf("Failed to insert test data: %v", err)
	}

	id, _ := result.LastInsertId()
	idStr := strconv.FormatInt(id, 10)

	// Now get it
	req := httptest.NewRequest(http.MethodGet, "/delivery-hubs/"+idStr, nil)
	rec := httptest.NewRecorder()

	// Add mux vars
	vars := map[string]string{"id": idStr}
	req = mux.SetURLVars(req, vars)

	ctx := createContext("GetDeliveryHub", "GET", "/delivery-hubs/{id}")
	handler.GetDeliveryHub(ctx, rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, rec.Code)
	}
}

func TestGetDeliveryHubNotFound(t *testing.T) {
	handler, db := createTestHandler(t)
	defer db.Close()

	req := httptest.NewRequest(http.MethodGet, "/delivery-hubs/999", nil)
	rec := httptest.NewRecorder()

	vars := map[string]string{"id": "999"}
	req = mux.SetURLVars(req, vars)

	ctx := createContext("GetDeliveryHub", "GET", "/delivery-hubs/{id}")
	handler.GetDeliveryHub(ctx, rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("Expected status %d, got %d", http.StatusNotFound, rec.Code)
	}
}

func TestGetDeliveryHubs(t *testing.T) {
	handler, db := createTestHandler(t)
	defer db.Close()

	// Insert test data
	polygonsJSON := `[[{"lat": 37.7749, "lng": -122.4194}]]`
	for i := 0; i < 3; i++ {
		_, err := db.Exec(
			"INSERT INTO delivery_hubs (name, business_id, polygons, created_at, updated_at) VALUES (?, ?, ?, ?, ?)",
			fmt.Sprintf("Hub %c", 'A'+i), "biz-123", polygonsJSON, time.Now(), time.Now())
		if err != nil {
			t.Fatalf("Failed to insert test data: %v", err)
		}
	}

	req := httptest.NewRequest(http.MethodGet, "/delivery-hubs", nil)
	rec := httptest.NewRecorder()

	ctx := createContext("ListDeliveryHubs", "GET", "/delivery-hubs")
	handler.GetDeliveryHubs(ctx, rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, rec.Code)
	}

	var response []models.DeliveryHub
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if len(response) != 3 {
		t.Errorf("Expected 3 delivery hubs, got %d", len(response))
	}
}

func TestGetDeliveryHubsByBusinessID(t *testing.T) {
	handler, db := createTestHandler(t)
	defer db.Close()

	// Insert test data with different business IDs
	polygonsJSON := `[[{"lat": 37.7749, "lng": -122.4194}]]`
	_, err := db.Exec(
		"INSERT INTO delivery_hubs (name, business_id, polygons, created_at, updated_at) VALUES (?, ?, ?, ?, ?)",
		"Hub 1", "biz-123", polygonsJSON, time.Now(), time.Now())
	if err != nil {
		t.Fatalf("Failed to insert test data: %v", err)
	}
	_, err = db.Exec(
		"INSERT INTO delivery_hubs (name, business_id, polygons, created_at, updated_at) VALUES (?, ?, ?, ?, ?)",
		"Hub 2", "biz-456", polygonsJSON, time.Now(), time.Now())
	if err != nil {
		t.Fatalf("Failed to insert test data: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/delivery-hubs?business_id=biz-123", nil)
	rec := httptest.NewRecorder()

	ctx := createContext("ListDeliveryHubs", "GET", "/delivery-hubs")
	handler.GetDeliveryHubs(ctx, rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, rec.Code)
	}

	var response []models.DeliveryHub
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if len(response) != 1 {
		t.Errorf("Expected 1 delivery hub, got %d", len(response))
	}
	if len(response) > 0 && response[0].BusinessID != "biz-123" {
		t.Errorf("Expected business_id biz-123, got %s", response[0].BusinessID)
	}
}

func TestUpdateDeliveryHub(t *testing.T) {
	handler, db := createTestHandler(t)
	defer db.Close()

	// Insert test data
	polygonsJSON := `[[{"lat": 37.7749, "lng": -122.4194}]]`
	result, err := db.Exec(
		"INSERT INTO delivery_hubs (name, business_id, polygons, created_at, updated_at) VALUES (?, ?, ?, ?, ?)",
		"Original Name", "biz-123", polygonsJSON, time.Now(), time.Now())
	if err != nil {
		t.Fatalf("Failed to insert test data: %v", err)
	}

	id, _ := result.LastInsertId()
	idStr := strconv.FormatInt(id, 10)

	// Update the hub
	newName := "Updated Name"
	reqBody := models.UpdateDeliveryHubRequest{
		Name: &newName,
	}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPut, "/delivery-hubs/"+idStr, bytes.NewReader(body))
	rec := httptest.NewRecorder()

	vars := map[string]string{"id": idStr}
	req = mux.SetURLVars(req, vars)

	ctx := createContext("UpdateDeliveryHub", "PUT", "/delivery-hubs/{id}")
	handler.UpdateDeliveryHub(ctx, rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, rec.Code)
	}
}

func TestUpdateDeliveryHubNotFound(t *testing.T) {
	handler, db := createTestHandler(t)
	defer db.Close()

	newName := "Updated Name"
	reqBody := models.UpdateDeliveryHubRequest{
		Name: &newName,
	}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPut, "/delivery-hubs/999", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	vars := map[string]string{"id": "999"}
	req = mux.SetURLVars(req, vars)

	ctx := createContext("UpdateDeliveryHub", "PUT", "/delivery-hubs/{id}")
	handler.UpdateDeliveryHub(ctx, rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("Expected status %d, got %d", http.StatusNotFound, rec.Code)
	}
}

func TestDeleteDeliveryHub(t *testing.T) {
	handler, db := createTestHandler(t)
	defer db.Close()

	// Insert test data
	polygonsJSON := `[[{"lat": 37.7749, "lng": -122.4194}]]`
	result, err := db.Exec(
		"INSERT INTO delivery_hubs (name, business_id, polygons, created_at, updated_at) VALUES (?, ?, ?, ?, ?)",
		"Hub to Delete", "biz-123", polygonsJSON, time.Now(), time.Now())
	if err != nil {
		t.Fatalf("Failed to insert test data: %v", err)
	}

	id, _ := result.LastInsertId()
	idStr := strconv.FormatInt(id, 10)

	// Delete the hub
	req := httptest.NewRequest(http.MethodDelete, "/delivery-hubs/"+idStr, nil)
	rec := httptest.NewRecorder()

	vars := map[string]string{"id": idStr}
	req = mux.SetURLVars(req, vars)

	ctx := createContext("DeleteDeliveryHub", "DELETE", "/delivery-hubs/{id}")
	handler.DeleteDeliveryHub(ctx, rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, rec.Code)
	}
}

func TestDeleteDeliveryHubNotFound(t *testing.T) {
	handler, db := createTestHandler(t)
	defer db.Close()

	req := httptest.NewRequest(http.MethodDelete, "/delivery-hubs/999", nil)
	rec := httptest.NewRecorder()

	vars := map[string]string{"id": "999"}
	req = mux.SetURLVars(req, vars)

	ctx := createContext("DeleteDeliveryHub", "DELETE", "/delivery-hubs/{id}")
	handler.DeleteDeliveryHub(ctx, rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("Expected status %d, got %d", http.StatusNotFound, rec.Code)
	}
}

func TestCreateDeliveryHubWithMultiplePolygons(t *testing.T) {
	handler, db := createTestHandler(t)
	defer db.Close()

	// Create a delivery hub with multiple polygons
	reqBody := models.CreateDeliveryHubRequest{
		Name:       "Multi-Polygon Hub",
		BusinessID: "biz-456",
		Polygons: models.Polygons{
			// First polygon
			{
				{Lat: 37.7749, Lng: -122.4194},
				{Lat: 37.7849, Lng: -122.4094},
				{Lat: 37.7649, Lng: -122.4294},
				{Lat: 37.7749, Lng: -122.4194},
			},
			// Second polygon
			{
				{Lat: 40.7128, Lng: -74.0060},
				{Lat: 40.7228, Lng: -73.9960},
				{Lat: 40.7028, Lng: -74.0160},
				{Lat: 40.7128, Lng: -74.0060},
			},
		},
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/delivery-hubs", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	ctx := createContext("CreateDeliveryHub", "POST", "/delivery-hubs")
	handler.CreateDeliveryHub(ctx, rec, req)

	if rec.Code != http.StatusCreated {
		t.Errorf("Expected status %d, got %d", http.StatusCreated, rec.Code)
	}

	var response models.DeliveryHub
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if len(response.Polygons) != 2 {
		t.Errorf("Expected 2 polygons, got %d", len(response.Polygons))
	}

	// Verify first polygon coordinates
	if len(response.Polygons) > 0 {
		if len(response.Polygons[0]) != 4 {
			t.Errorf("Expected 4 coordinates in first polygon, got %d", len(response.Polygons[0]))
		}
		if response.Polygons[0][0].Lat != 37.7749 {
			t.Errorf("Expected lat 37.7749, got %f", response.Polygons[0][0].Lat)
		}
	}
}
