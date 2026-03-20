# Delivery Hubs API Test Documentation

This document provides curl commands to manually test the Delivery Hubs API.

## Prerequisites

1. Start the server:
```bash
go run main.go --command start
```

2. The server will start on port 8080 with the following endpoints:
   - Health Check: `GET /health` (no auth required)
   - Delivery Hubs: `GET/POST/PUT/DELETE /delivery-hubs` (Bearer auth required)

3. Authentication token: `secret-token`

---

## API Endpoints

### 1. Health Check

**Request:**
```bash
curl -X GET http://localhost:8080/health
```

**Expected Response (200 OK):**
```json
{
  "status": "healthy",
  "service": "delivery-hub-service"
}
```

---

### 2. Create Delivery Hub

Create a new delivery hub with polygon shapes.

**Request with single polygon:**
```bash
curl -X POST http://localhost:8080/delivery-hubs \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer secret-token" \
  -d '{
    "name": "Downtown Delivery Hub",
    "business_id": "biz-123",
    "polygons": [
      [
        {"lat": 37.7749, "lng": -122.4194},
        {"lat": 37.7849, "lng": -122.4094},
        {"lat": 37.7649, "lng": -122.4294},
        {"lat": 37.7749, "lng": -122.4194}
      ]
    ]
  }'
```

**Request with multiple polygons:**
```bash
curl -X POST http://localhost:8080/delivery-hubs \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer secret-token" \
  -d '{
    "name": "Multi-Zone Hub",
    "business_id": "biz-456",
    "polygons": [
      [
        {"lat": 37.7749, "lng": -122.4194},
        {"lat": 37.7849, "lng": -122.4094},
        {"lat": 37.7649, "lng": -122.4294},
        {"lat": 37.7749, "lng": -122.4194}
      ],
      [
        {"lat": 40.7128, "lng": -74.0060},
        {"lat": 40.7228, "lng": -73.9960},
        {"lat": 40.7028, "lng": -74.0160},
        {"lat": 40.7128, "lng": -74.0060}
      ]
    ]
  }'
```

**Expected Response (201 Created):**
```json
{
  "id": 1,
  "name": "Downtown Delivery Hub",
  "business_id": "biz-123",
  "polygons": [
    [
      {"lat": 37.7749, "lng": -122.4194},
      {"lat": 37.7849, "lng": -122.4094},
      {"lat": 37.7649, "lng": -122.4294},
      {"lat": 37.7749, "lng": -122.4194}
    ]
  ],
  "created_at": "2026-03-20T07:30:00Z",
  "updated_at": "2026-03-20T07:30:00Z"
}
```

**Error Response - Missing Name (400 Bad Request):**
```bash
curl -X POST http://localhost:8080/delivery-hubs \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer secret-token" \
  -d '{
    "business_id": "biz-123",
    "polygons": []
  }'
```

**Expected Error Response:**
```json
{
  "Message": "Name is required"
}
```

**Error Response - Missing Business ID (400 Bad Request):**
```bash
curl -X POST http://localhost:8080/delivery-hubs \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer secret-token" \
  -d '{
    "name": "Test Hub",
    "polygons": []
  }'
```

**Error Response - Missing Polygons (400 Bad Request):**
```bash
curl -X POST http://localhost:8080/delivery-hubs \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer secret-token" \
  -d '{
    "name": "Test Hub",
    "business_id": "biz-123"
  }'
```

**Error Response - Unauthorized (401 Unauthorized):**
```bash
curl -X POST http://localhost:8080/delivery-hubs \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Test Hub",
    "business_id": "biz-123",
    "polygons": [[{"lat": 37.7749, "lng": -122.4194}]]
  }'
```

---

### 3. Get All Delivery Hubs

**Request:**
```bash
curl -X GET http://localhost:8080/delivery-hubs \
  -H "Authorization: Bearer secret-token"
```

**Expected Response (200 OK):**
```json
[
  {
    "id": 1,
    "name": "Downtown Delivery Hub",
    "business_id": "biz-123",
    "polygons": [...],
    "created_at": "2026-03-20T07:30:00Z",
    "updated_at": "2026-03-20T07:30:00Z"
  },
  {
    "id": 2,
    "name": "Multi-Zone Hub",
    "business_id": "biz-456",
    "polygons": [...],
    "created_at": "2026-03-20T07:35:00Z",
    "updated_at": "2026-03-20T07:35:00Z"
  }
]
```

---

### 4. Get Delivery Hubs by Business ID

Filter delivery hubs by business_id query parameter.

**Request:**
```bash
curl -X GET "http://localhost:8080/delivery-hubs?business_id=biz-123" \
  -H "Authorization: Bearer secret-token"
```

**Expected Response (200 OK):**
```json
[
  {
    "id": 1,
    "name": "Downtown Delivery Hub",
    "business_id": "biz-123",
    "polygons": [...],
    "created_at": "2026-03-20T07:30:00Z",
    "updated_at": "2026-03-20T07:30:00Z"
  }
]
```

---

### 5. Get Single Delivery Hub

**Request:**
```bash
curl -X GET http://localhost:8080/delivery-hubs/1 \
  -H "Authorization: Bearer secret-token"
```

**Expected Response (200 OK):**
```json
{
  "id": 1,
  "name": "Downtown Delivery Hub",
  "business_id": "biz-123",
  "polygons": [
    [
      {"lat": 37.7749, "lng": -122.4194},
      {"lat": 37.7849, "lng": -122.4094},
      {"lat": 37.7649, "lng": -122.4294},
      {"lat": 37.7749, "lng": -122.4194}
    ]
  ],
  "created_at": "2026-03-20T07:30:00Z",
  "updated_at": "2026-03-20T07:30:00Z"
}
```

**Error Response - Not Found (404 Not Found):**
```bash
curl -X GET http://localhost:8080/delivery-hubs/999 \
  -H "Authorization: Bearer secret-token"
```

**Expected Error Response:**
```json
{
  "Message": "Delivery hub not found"
}
```

**Error Response - Invalid ID (400 Bad Request):**
```bash
curl -X GET http://localhost:8080/delivery-hubs/invalid \
  -H "Authorization: Bearer secret-token"
```

---

### 6. Update Delivery Hub

Update an existing delivery hub. Only the fields provided will be updated.

**Request - Update Name:**
```bash
curl -X PUT http://localhost:8080/delivery-hubs/1 \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer secret-token" \
  -d '{
    "name": "Updated Downtown Hub"
  }'
```

**Request - Update Polygons:**
```bash
curl -X PUT http://localhost:8080/delivery-hubs/1 \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer secret-token" \
  -d '{
    "polygons": [
      [
        {"lat": 38.7749, "lng": -123.4194},
        {"lat": 38.7849, "lng": -123.4094},
        {"lat": 38.7649, "lng": -123.4294},
        {"lat": 38.7749, "lng": -123.4194}
      ]
    ]
  }'
```

**Request - Update Both:**
```bash
curl -X PUT http://localhost:8080/delivery-hubs/1 \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer secret-token" \
  -d '{
    "name": "Updated Hub",
    "polygons": [
      [
        {"lat": 39.7749, "lng": -124.4194},
        {"lat": 39.7849, "lng": -124.4094},
        {"lat": 39.7649, "lng": -124.4294},
        {"lat": 39.7749, "lng": -124.4194}
      ]
    ]
  }'
```

**Expected Response (200 OK):**
```json
{
  "message": "Delivery hub updated successfully"
}
```

**Error Response - No Fields (400 Bad Request):**
```bash
curl -X PUT http://localhost:8080/delivery-hubs/1 \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer secret-token" \
  -d '{}'
```

**Expected Error Response:**
```json
{
  "Message": "No fields to update"
}
```

**Error Response - Not Found (404 Not Found):**
```bash
curl -X PUT http://localhost:8080/delivery-hubs/999 \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer secret-token" \
  -d '{
    "name": "Updated Hub"
  }'
```

---

### 7. Delete Delivery Hub

**Request:**
```bash
curl -X DELETE http://localhost:8080/delivery-hubs/1 \
  -H "Authorization: Bearer secret-token"
```

**Expected Response (200 OK):**
```json
{
  "message": "Delivery hub deleted successfully"
}
```

**Error Response - Not Found (404 Not Found):**
```bash
curl -X DELETE http://localhost:8080/delivery-hubs/999 \
  -H "Authorization: Bearer secret-token"
```

---

## Complete Test Flow

Here's a complete test flow to verify all endpoints:

```bash
# 1. Check health
curl -X GET http://localhost:8080/health

# 2. Create a delivery hub
curl -X POST http://localhost:8080/delivery-hubs \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer secret-token" \
  -d '{
    "name": "Test Hub",
    "business_id": "biz-test",
    "polygons": [[{"lat": 37.7749, "lng": -122.4194}, {"lat": 37.7849, "lng": -122.4094}, {"lat": 37.7649, "lng": -122.4294}, {"lat": 37.7749, "lng": -122.4194}]]
  }'

# 3. List all delivery hubs
curl -X GET http://localhost:8080/delivery-hubs \
  -H "Authorization: Bearer secret-token"

# 4. Get specific delivery hub (replace ID with actual ID from step 2)
curl -X GET http://localhost:8080/delivery-hubs/1 \
  -H "Authorization: Bearer secret-token"

# 5. Update delivery hub
curl -X PUT http://localhost:8080/delivery-hubs/1 \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer secret-token" \
  -d '{"name": "Updated Test Hub"}'

# 6. Verify update
curl -X GET http://localhost:8080/delivery-hubs/1 \
  -H "Authorization: Bearer secret-token"

# 7. Delete delivery hub
curl -X DELETE http://localhost:8080/delivery-hubs/1 \
  -H "Authorization: Bearer secret-token"

# 8. Verify deletion (should return 404)
curl -X GET http://localhost:8080/delivery-hubs/1 \
  -H "Authorization: Bearer secret-token"
```

---

## Polygon Format

Polygons are represented as a JSON array of polygon shapes. Each polygon is an array of coordinate objects with `lat` (latitude) and `lng` (longitude) fields.

### Single Polygon Example:
```json
[
  [
    {"lat": 37.7749, "lng": -122.4194},
    {"lat": 37.7849, "lng": -122.4094},
    {"lat": 37.7649, "lng": -122.4294},
    {"lat": 37.7749, "lng": -122.4194}
  ]
]
```

### Multiple Polygons Example:
```json
[
  [
    {"lat": 37.7749, "lng": -122.4194},
    {"lat": 37.7849, "lng": -122.4094},
    {"lat": 37.7649, "lng": -122.4294},
    {"lat": 37.7749, "lng": -122.4194}
  ],
  [
    {"lat": 40.7128, "lng": -74.0060},
    {"lat": 40.7228, "lng": -73.9960},
    {"lat": 40.7028, "lng": -74.0160},
    {"lat": 40.7128, "lng": -74.0060}
  ]
]
```

Note: The first and last coordinates should be the same to close the polygon.
