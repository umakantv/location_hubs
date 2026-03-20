-- Migration: delivery_hubs
-- Create table for storing delivery hubs with polygon shapes

-- Create delivery_hubs table
CREATE TABLE IF NOT EXISTS delivery_hubs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    business_id TEXT NOT NULL,
    polygons TEXT NOT NULL, -- JSON array of polygon shapes with (lat, lng) coordinates
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- Create index on business_id for faster lookups
CREATE INDEX IF NOT EXISTS idx_delivery_hubs_business_id ON delivery_hubs(business_id);
