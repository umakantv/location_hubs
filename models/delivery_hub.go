package models

import (
	"database/sql/driver"
	"encoding/json"
	"time"
)

// Coordinate represents a single point with latitude and longitude
type Coordinate struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

// Polygon represents a polygon shape as an array of coordinates
type Polygon []Coordinate

// Polygons represents a collection of polygon shapes
type Polygons []Polygon

// Value implements the driver.Valuer interface for database storage
func (p Polygons) Value() (driver.Value, error) {
	return json.Marshal(p)
}

// Scan implements the sql.Scanner interface for database retrieval
func (p *Polygons) Scan(value interface{}) error {
	if value == nil {
		*p = Polygons{}
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, p)
}

// DeliveryHub represents a delivery hub in the system
type DeliveryHub struct {
	ID         int       `json:"id" db:"id"`
	Name       string    `json:"name" db:"name"`
	BusinessID string    `json:"business_id" db:"business_id"`
	Polygons   Polygons  `json:"polygons" db:"polygons"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time `json:"updated_at" db:"updated_at"`
}

// CreateDeliveryHubRequest represents the request to create a delivery hub
type CreateDeliveryHubRequest struct {
	Name       string   `json:"name"`
	BusinessID string   `json:"business_id"`
	Polygons   Polygons `json:"polygons"`
}

// UpdateDeliveryHubRequest represents the request to update a delivery hub
type UpdateDeliveryHubRequest struct {
	Name     *string   `json:"name,omitempty"`
	Polygons *Polygons `json:"polygons,omitempty"`
}

// Location represents a single location with an identifier and coordinates
type Location struct {
	ID  string  `json:"id"`
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

// CheckLocationsRequest represents the request to check locations against delivery hubs
type CheckLocationsRequest struct {
	BusinessID string     `json:"business_id"`
	Locations  []Location `json:"locations"`
}

// LocationCheckResult represents the result for a single location check
type LocationCheckResult struct {
	ID       string      `json:"id"`
	Lat      float64     `json:"lat"`
	Lng      float64     `json:"lng"`
	Hub      *DeliveryHub `json:"hub,omitempty"`
	Found    bool        `json:"found"`
}

// BoundaryPolygonRequest represents the request to compute a boundary polygon
type BoundaryPolygonRequest struct {
	Coordinates []Coordinate `json:"coordinates"`
}

// BoundaryPolygonResponse represents the response with the computed boundary polygon
type BoundaryPolygonResponse struct {
	Vertices []Coordinate `json:"vertices"`
	Count    int          `json:"count"`
}
