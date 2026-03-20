# Boundary Polygon API Documentation

This document describes the `/boundary-polygon` endpoint which computes the convex hull (minimum enclosing boundary polygon) for a set of geographic coordinates.

---

## Endpoint

**POST /boundary-polygon**

Compute the convex hull of given (lat, lng) coordinate points.

---

## Authentication

Bearer token required in `Authorization` header:
```
Authorization: Bearer secret-token
```

---

## Request Body

```json
{
  "coordinates": [
    { "lat": number, "lng": number },
    ...
  ]
}
```

### Field Descriptions

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `coordinates` | array | Yes | Array of coordinate objects (minimum 3) |
| `coordinates[].lat` | number | Yes | Latitude (decimal degrees) |
| `coordinates[].lng` | number | Yes | Longitude (decimal degrees) |

### Constraints

- Minimum 3 coordinates required
- Duplicate points are automatically removed
- Collinear points on edges are filtered (only convex hull vertices returned)

---

## Response

```json
{
  "vertices": [
    { "lat": number, "lng": number },
    ...
  ],
  "count": number
}
```

### Response Fields

| Field | Type | Description |
|-------|------|-------------|
| `vertices` | array | Ordered list of polygon vertices (counterclockwise, starting from bottom-left) |
| `vertices[].lat` | number | Latitude of vertex |
| `vertices[].lng` | number | Longitude of vertex |
| `count` | number | Number of vertices in the boundary polygon |

---

## How It Works

The endpoint uses **Andrew's Monotone Chain algorithm** for computing the convex hull:

1. Sort all points lexicographically (by lng, then by lat)
2. Remove duplicate points
3. Build lower hull (left to right)
4. Build upper hull (right to left)
5. Concatenate (removing duplicate endpoints)

**Time complexity:** O(n log n)  
**Space complexity:** O(n)

The algorithm returns vertices in **counterclockwise order**, starting from the lexicographically smallest point (bottom-left corner).

---

## Example Requests

### Simple Square

```bash
curl -X POST http://localhost:8080/boundary-polygon \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer secret-token" \
  -d '{
    "coordinates": [
      {"lat": 0, "lng": 0},
      {"lat": 0, "lng": 10},
      {"lat": 10, "lng": 10},
      {"lat": 10, "lng": 0}
    ]
  }'
```

**Response:**
```json
{
  "vertices": [
    {"lat": 0, "lng": 0},
    {"lat": 10, "lng": 0},
    {"lat": 10, "lng": 10},
    {"lat": 0, "lng": 10}
  ],
  "count": 4
}
```

### Square with Interior Point

```bash
curl -X POST http://localhost:8080/boundary-polygon \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer secret-token" \
  -d '{
    "coordinates": [
      {"lat": 0, "lng": 0},
      {"lat": 0, "lng": 10},
      {"lat": 10, "lng": 10},
      {"lat": 10, "lng": 0},
      {"lat": 5, "lng": 5}
    ]
  }'
```

**Response:** 4 vertices (center point excluded from hull)

```json
{
  "vertices": [
    {"lat": 0, "lng": 0},
    {"lat": 10, "lng": 0},
    {"lat": 10, "lng": 10},
    {"lat": 0, "lng": 10}
  ],
  "count": 4
}
```

### Real-World Coordinates (San Francisco Area)

```bash
curl -X POST http://localhost:8080/boundary-polygon \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer secret-token" \
  -d '{
    "coordinates": [
      {"lat": 37.7749, "lng": -122.4194},
      {"lat": 37.7849, "lng": -122.4094},
      {"lat": 37.7649, "lng": -122.4094},
      {"lat": 37.7649, "lng": -122.4294},
      {"lat": 37.7849, "lng": -122.4294}
    ]
  }'
```

---

## Example Responses

### Triangle

**Request:**
```bash
curl -X POST http://localhost:8080/boundary-polygon \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer secret-token" \
  -d '{
    "coordinates": [
      {"lat": 0, "lng": 0},
      {"lat": 10, "lng": 0},
      {"lat": 5, "lng": 10}
    ]
  }'
```

**Response:**
```json
{
  "vertices": [
    {"lat": 0, "lng": 0},
    {"lat": 10, "lng": 0},
    {"lat": 5, "lng": 10}
  ],
  "count": 3
}
```

### Degenerate (Collinear Points)

**Request:**
```bash
curl -X POST http://localhost:8080/boundary-polygon \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer secret-token" \
  -d '{
    "coordinates": [
      {"lat": 0, "lng": 0},
      {"lat": 0, "lng": 5},
      {"lat": 0, "lng": 10},
      {"lat": 0, "lng": 3}
    ]
  }'
```

**Response:** Only 2 endpoints (all points collinear)

```json
{
  "vertices": [
    {"lat": 0, "lng": 0},
    {"lat": 0, "lng": 10}
  ],
  "count": 2
}
```

---

## Error Responses

### Too Few Coordinates (400 Bad Request)

**Request:**
```bash
curl -X POST http://localhost:8080/boundary-polygon \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer secret-token" \
  -d '{
    "coordinates": [
      {"lat": 0, "lng": 0},
      {"lat": 10, "lng": 10}
    ]
  }'
```

**Response:**
```json
{
  "Message": "At least 3 coordinates required"
}
```

### Invalid JSON (400 Bad Request)

**Request:**
```bash
curl -X POST http://localhost:8080/boundary-polygon \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer secret-token" \
  -d 'not valid json'
```

**Response:**
```json
{
  "Message": "Invalid JSON"
}
```

### Empty Coordinates (400 Bad Request)

**Request:**
```bash
curl -X POST http://localhost:8080/boundary-polygon \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer secret-token" \
  -d '{
    "coordinates": []
  }'
```

**Response:**
```json
{
  "Message": "At least 3 coordinates required"
}
```

### Unauthorized (401)

Request without Bearer token returns 401.

---

## Algorithm Details

### Andrew's Monotone Chain

1. **Sort:** Points sorted by (lng, lat) lexicographically
2. **Dedup:** Remove duplicate coordinates
3. **Lower hull:** Iterate left-to-right, keep points where turn is counterclockwise
4. **Upper hull:** Iterate right-to-left, keep points where turn is counterclockwise
5. **Merge:** Concatenate lower + upper (remove duplicate endpoints)

### Cross Product

The `cross(o, a, b)` function computes the 2D cross product of vectors OA and OB:
```
cross = (a.lng - o.lng) * (b.lat - o.lat) - (a.lat - o.lat) * (b.lng - o.lng)
```

- Positive: counterclockwise turn (keep point)
- Negative: clockwise turn (discard point from hull)
- Zero: collinear (discard for strict convex hull)

### Output Order

Vertices are returned in **counterclockwise order**, starting from the bottom-left (lexicographically smallest) point.

---

## Complete Test Flow

```bash
# 1. Compute boundary of a simple polygon
curl -X POST http://localhost:8080/boundary-polygon \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer secret-token" \
  -d '{
    "coordinates": [
      {"lat": 0, "lng": 0},
      {"lat": 0, "lng": 10},
      {"lat": 10, "lng": 10},
      {"lat": 10, "lng": 0},
      {"lat": 5, "lng": 5}
    ]
  }'

# Expected: 4 vertices forming the square (center excluded)

# 2. Verify minimum 3 points required
curl -X POST http://localhost:8080/boundary-polygon \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer secret-token" \
  -d '{
    "coordinates": [
      {"lat": 0, "lng": 0},
      {"lat": 10, "lng": 10}
    ]
  }'

# Expected: 400 Bad Request

# 3. Real coordinates test
curl -X POST http://localhost:8080/boundary-polygon \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer secret-token" \
  -d '{
    "coordinates": [
      {"lat": 37.7749, "lng": -122.4194},
      {"lat": 37.7849, "lng": -122.4094},
      {"lat": 37.7649, "lng": -122.4094},
      {"lat": 37.7649, "lng": -122.4294}
    ]
  }'

# Expected: 4 vertices in counterclockwise order
```
