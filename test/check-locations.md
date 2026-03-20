# Check Locations API Documentation

This document describes the `/check-locations` endpoint which checks if given locations fall within any delivery hub polygons for a business.

---

## Endpoint

**POST /check-locations**

Check multiple locations against delivery hub polygons for a business.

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
  "business_id": "string (required)",
  "locations": [
    {
      "id": "string (required) - unique identifier for this location",
      "lat": "number (required) - latitude coordinate",
      "lng": "number (required) - longitude coordinate"
    }
  ]
}
```

### Field Descriptions

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `business_id` | string | Yes | The business ID to check hubs for |
| `locations` | array | Yes | Array of locations to check (minimum 1) |
| `locations[].id` | string | Yes | Unique identifier for the location (returned in response) |
| `locations[].lat` | number | Yes | Latitude coordinate (decimal degrees) |
| `locations[].lng` | number | Yes | Longitude coordinate (decimal degrees) |

---

## Response

Returns a JSON array of results, one for each input location, preserving order.

```json
[
  {
    "id": "string",
    "lat": number,
    "lng": number,
    "hub": {
      "id": number,
      "name": "string",
      "business_id": "string",
      "polygons": [...],
      "created_at": "datetime",
      "updated_at": "datetime"
    },
    "found": boolean
  }
]
```

### Response Fields

| Field | Type | Description |
|-------|------|-------------|
| `id` | string | The original location identifier from request |
| `lat` | number | The original latitude from request |
| `lng` | number | The original longitude from request |
| `hub` | object (optional) | Delivery hub data if location is inside a polygon, null otherwise |
| `hub.id` | number | Hub database ID |
| `hub.name` | string | Hub name |
| `hub.business_id` | string | Hub's business ID |
| `hub.polygons` | array | Array of polygon shapes |
| `hub.created_at` | string | ISO datetime when hub was created |
| `hub.updated_at` | string | ISO datetime when hub was last updated |
| `found` | boolean | `true` if location is inside any hub's polygon, `false` otherwise |

---

## Example Requests

### Basic Request

```bash
curl -X POST http://localhost:8080/check-locations \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer secret-token" \
  -d '{
    "business_id": "abcd",
    "locations": [
      {
        "id": "l_123",
        "lat": 37.7749,
        "lng": -122.4194
      }
    ]
  }'
```

### Multiple Locations

```bash
curl -X POST http://localhost:8080/check-locations \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer secret-token" \
  -d '{
    "business_id": "abcd",
    "locations": [
      {
        "id": "loc_1",
        "lat": 37.7749,
        "lng": -122.4194
      },
      {
        "id": "loc_2",
        "lat": 40.7128,
        "lng": -74.0060
      },
      {
        "id": "loc_3",
        "lat": 51.5074,
        "lng": -0.1278
      }
    ]
  }'
```

---

## Example Responses

### Location Found in Hub

```json
[
  {
    "id": "l_123",
    "lat": 37.7749,
    "lng": -122.4194,
    "hub": {
      "id": 1,
      "name": "Downtown Delivery Hub",
      "business_id": "abcd",
      "polygons": [
        [
          {"lat": 37.7849, "lng": -122.4294},
          {"lat": 37.7849, "lng": -122.4094},
          {"lat": 37.7649, "lng": -122.4094},
          {"lat": 37.7649, "lng": -122.4294},
          {"lat": 37.7849, "lng": -122.4294}
        ]
      ],
      "created_at": "2026-03-20T10:00:00Z",
      "updated_at": "2026-03-20T10:00:00Z"
    },
    "found": true
  }
]
```

### Location Not Found

```json
[
  {
    "id": "l_456",
    "lat": 51.5074,
    "lng": -0.1278,
    "hub": null,
    "found": false
  }
]
```

### Mixed Results (Multiple Locations)

```json
[
  {
    "id": "loc_1",
    "lat": 37.7749,
    "lng": -122.4194,
    "hub": {
      "id": 1,
      "name": "SF Hub",
      "business_id": "abcd",
      "polygons": [...],
      "created_at": "2026-03-20T10:00:00Z",
      "updated_at": "2026-03-20T10:00:00Z"
    },
    "found": true
  },
  {
    "id": "loc_2",
    "lat": 40.7128,
    "lng": -74.0060,
    "hub": {
      "id": 2,
      "name": "NYC Hub",
      "business_id": "abcd",
      "polygons": [...],
      "created_at": "2026-03-20T10:00:00Z",
      "updated_at": "2026-03-20T10:00:00Z"
    },
    "found": true
  },
  {
    "id": "loc_3",
    "lat": 51.5074,
    "lng": -0.1278,
    "hub": null,
    "found": false
  }
]
```

---

## Error Responses

### Missing Business ID (400 Bad Request)

**Request:**
```bash
curl -X POST http://localhost:8080/check-locations \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer secret-token" \
  -d '{
    "business_id": "",
    "locations": [{"id": "l_1", "lat": 37.7749, "lng": -122.4194}]
  }'
```

**Response:**
```json
{
  "Message": "Business ID is required"
}
```

### Missing Locations (400 Bad Request)

**Request:**
```bash
curl -X POST http://localhost:8080/check-locations \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer secret-token" \
  -d '{
    "business_id": "abcd",
    "locations": []
  }'
```

**Response:**
```json
{
  "Message": "At least one location is required"
}
```

### Missing Location ID (400 Bad Request)

**Request:**
```bash
curl -X POST http://localhost:8080/check-locations \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer secret-token" \
  -d '{
    "business_id": "abcd",
    "locations": [{"id": "", "lat": 37.7749, "lng": -122.4194}]
  }'
```

**Response:**
```json
{
  "Message": "Location ID is required"
}
```

### Invalid JSON (400 Bad Request)

**Request:**
```bash
curl -X POST http://localhost:8080/check-locations \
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

### Unauthorized (401)

**Request without Bearer token:**
```bash
curl -X POST http://localhost:8080/check-locations \
  -H "Content-Type: application/json" \
  -d '{
    "business_id": "abcd",
    "locations": [{"id": "l_1", "lat": 37.7749, "lng": -122.4194}]
  }'
```

---

## How It Works

1. The API receives a `business_id` and list of locations
2. It queries all delivery hubs for that business from the database
3. For each location, it checks if the (lat, lng) point falls inside any polygon of any hub
4. Uses the **ray casting algorithm** for point-in-polygon detection
5. Returns results preserving input order, with:
   - Original `id`, `lat`, `lng` echoed back
   - `found: true` and hub data if inside a polygon
   - `found: false` and `hub: null` if outside all polygons

### Polygon Requirements

- Each polygon must have at least 3 vertices
- Coordinates should be ordered (clockwise or counter-clockwise)
- First and last coordinate should be the same to close the polygon
- Multiple polygons per hub are supported (location is found if inside ANY polygon)

---

## Complete Test Flow

```bash
# 1. Create a delivery hub first
curl -X POST http://localhost:8080/delivery-hubs \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer secret-token" \
  -d '{
    "name": "Test Hub",
    "business_id": "test-biz",
    "polygons": [[
      {"lat": 0, "lng": 0},
      {"lat": 0, "lng": 10},
      {"lat": 10, "lng": 10},
      {"lat": 10, "lng": 0},
      {"lat": 0, "lng": 0}
    ]]
  }'

# 2. Check locations (replace <hub_id> note: this is just example, hub uses internal polygon)
curl -X POST http://localhost:8080/check-locations \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer secret-token" \
  -d '{
    "business_id": "test-biz",
    "locations": [
      {"id": "inside", "lat": 5, "lng": 5},
      {"id": "outside", "lat": 50, "lng": 50}
    ]
  }'

# Expected response: "inside" found=true, "outside" found=false
```
