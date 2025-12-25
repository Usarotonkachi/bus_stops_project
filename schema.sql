-- Database schema for Bus Stops GTFS import
-- This SQL file creates the necessary tables for importing GTFS data

-- Create database (if not exists)
CREATE DATABASE IF NOT EXISTS busstops CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE busstops;

-- Create bamba_stops table for stops.txt import
CREATE TABLE IF NOT EXISTS bamba_stops (
    stop_id VARCHAR(255) NOT NULL PRIMARY KEY,
    stop_code VARCHAR(255),
    stop_name VARCHAR(255),
    stop_desc TEXT,
    stop_lat VARCHAR(50),
    stop_lon VARCHAR(50),
    zone_id VARCHAR(255),
    location_type VARCHAR(10),
    parent_station VARCHAR(255),
    stop_region VARCHAR(255),
    zone_name VARCHAR(255),
    authority VARCHAR(255),
    INDEX idx_stop_name (stop_name),
    INDEX idx_stop_region (stop_region),
    INDEX idx_coordinates (stop_lat, stop_lon)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Create routes table for routes.txt import (needed for buses endpoint)
CREATE TABLE IF NOT EXISTS routes (
    route_id VARCHAR(255) NOT NULL PRIMARY KEY,
    agency_id VARCHAR(255),
    route_short_name VARCHAR(255),
    route_long_name VARCHAR(255),
    route_type VARCHAR(10),
    route_color VARCHAR(6),
    route_text_color VARCHAR(6),
    INDEX idx_route_short_name (route_short_name),
    INDEX idx_route_long_name (route_long_name)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Create trips table for trips.txt import (needed for buses and arrivals endpoints)
CREATE TABLE IF NOT EXISTS trips (
    route_id VARCHAR(255),
    service_id VARCHAR(255),
    trip_id VARCHAR(255) NOT NULL PRIMARY KEY,
    trip_headsign VARCHAR(255),
    trip_short_name VARCHAR(255),
    direction_id VARCHAR(10),
    block_id VARCHAR(255),
    shape_id VARCHAR(255),
    INDEX idx_route_id (route_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Create stop_times table for stop_times.txt import (needed for arrivals endpoint)
CREATE TABLE IF NOT EXISTS stop_times (
    trip_id VARCHAR(255),
    arrival_time VARCHAR(50),
    departure_time VARCHAR(50),
    stop_id VARCHAR(255),
    stop_sequence INT,
    stop_headsign VARCHAR(255),
    pickup_type VARCHAR(10),
    drop_off_type VARCHAR(10),
    INDEX idx_trip_id (trip_id),
    INDEX idx_stop_id (stop_id),
    INDEX idx_arrival_time (arrival_time)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Instructions for importing GTFS data:
-- 
-- 1. Download GTFS file from https://peatus.ee/gtfs/gtfs.zip
-- 2. Extract all files
-- 
-- 3. Import stops.txt (REQUIRED):
--    LOAD DATA LOCAL INFILE '/path/to/stops.txt'
--    INTO TABLE bamba_stops
--    FIELDS TERMINATED BY ',' 
--    OPTIONALLY ENCLOSED BY '"'
--    LINES TERMINATED BY '\n'
--    IGNORE 1 ROWS
--    (stop_id, stop_code, stop_name, stop_lat, stop_lon, zone_id, @alias, @stop_area, stop_desc, @lest_x, @lest_y, zone_name, authority)
--    SET stop_region = COALESCE(NULLIF(zone_name, ''), authority, NULL);
--
-- 4. Import routes.txt (REQUIRED for buses endpoint):
--    LOAD DATA LOCAL INFILE '/path/to/routes.txt'
--    INTO TABLE routes
--    FIELDS TERMINATED BY ',' 
--    OPTIONALLY ENCLOSED BY '"'
--    LINES TERMINATED BY '\n'
--    IGNORE 1 ROWS;
--
-- 5. Import trips.txt (REQUIRED for buses and arrivals endpoints):
--    LOAD DATA LOCAL INFILE '/path/to/trips.txt'
--    INTO TABLE trips
--    FIELDS TERMINATED BY ',' 
--    OPTIONALLY ENCLOSED BY '"'
--    LINES TERMINATED BY '\n'
--    IGNORE 1 ROWS;
--
-- 6. Import stop_times.txt (REQUIRED for arrivals endpoint):
--    LOAD DATA LOCAL INFILE '/path/to/stop_times.txt'
--    INTO TABLE stop_times
--    FIELDS TERMINATED BY ',' 
--    OPTIONALLY ENCLOSED BY '"'
--    LINES TERMINATED BY '\n'
--    IGNORE 1 ROWS
--    (trip_id, arrival_time, departure_time, stop_id, stop_sequence, stop_headsign, pickup_type, drop_off_type);
