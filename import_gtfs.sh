#!/bin/bash

# GTFS Data Import Script
# This script helps import GTFS data into MySQL database

DB_USER="root"
DB_PASS="root"
DB_NAME="busstops"
GTFS_DIR="./gtfs_data"

echo "GTFS Data Import Script"
echo "======================="

# Check if MySQL is available
if ! command -v mysql &> /dev/null; then
    echo "Error: MySQL client is not installed or not in PATH"
    exit 1
fi

# Create GTFS data directory if it doesn't exist
if [ ! -d "$GTFS_DIR" ]; then
    echo "Creating GTFS data directory..."
    mkdir -p "$GTFS_DIR"
fi

# Check if GTFS files exist
if [ ! -f "$GTFS_DIR/stops.txt" ]; then
    echo "Warning: stops.txt not found in $GTFS_DIR"
    echo "Please download GTFS data from https://peatus.ee/gtfs/gtfs.zip"
    echo "and extract it to $GTFS_DIR directory"
    read -p "Press Enter to continue anyway or Ctrl+C to exit..."
fi

# Get absolute path
GTFS_DIR=$(cd "$GTFS_DIR" && pwd)

echo "Using GTFS directory: $GTFS_DIR"
echo ""

# Prompt for database password
read -sp "Enter MySQL password for user '$DB_USER': " DB_PASS
echo ""

# Test database connection
echo "Testing database connection..."
if ! mysql -u "$DB_USER" -p"$DB_PASS" -e "USE $DB_NAME;" 2>/dev/null; then
    echo "Error: Cannot connect to database or database does not exist"
    echo "Please create the database first using: mysql -u root -p < schema.sql"
    exit 1
fi

echo "Database connection successful!"
echo ""

# Enable local_infile
echo "Enabling local_infile..."
mysql -u "$DB_USER" -p"$DB_PASS" -e "SET GLOBAL local_infile = 1;" 2>/dev/null

# Import stops.txt
if [ -f "$GTFS_DIR/stops.txt" ]; then
    echo "Importing stops.txt..."
    mysql -u "$DB_USER" -p"$DB_PASS" --local-infile=1 "$DB_NAME" <<EOF
LOAD DATA LOCAL INFILE '$GTFS_DIR/stops.txt'
INTO TABLE bamba_stops
FIELDS TERMINATED BY ',' 
OPTIONALLY ENCLOSED BY '"'
LINES TERMINATED BY '\n'
IGNORE 1 ROWS
(stop_id, stop_code, stop_name, stop_desc, stop_lat, stop_lon, zone_id, location_type, parent_station, @stop_region)
SET stop_region = NULLIF(@stop_region, '');
EOF
    if [ $? -eq 0 ]; then
        echo "✓ stops.txt imported successfully"
    else
        echo "✗ Error importing stops.txt"
    fi
else
    echo "✗ stops.txt not found, skipping..."
fi

# Import routes.txt
if [ -f "$GTFS_DIR/routes.txt" ]; then
    echo "Importing routes.txt..."
    mysql -u "$DB_USER" -p"$DB_PASS" --local-infile=1 "$DB_NAME" <<EOF
LOAD DATA LOCAL INFILE '$GTFS_DIR/routes.txt'
INTO TABLE routes
FIELDS TERMINATED BY ',' 
OPTIONALLY ENCLOSED BY '"'
LINES TERMINATED BY '\n'
IGNORE 1 ROWS;
EOF
    if [ $? -eq 0 ]; then
        echo "✓ routes.txt imported successfully"
    else
        echo "✗ Error importing routes.txt"
    fi
else
    echo "✗ routes.txt not found, skipping..."
fi

# Import trips.txt
if [ -f "$GTFS_DIR/trips.txt" ]; then
    echo "Importing trips.txt..."
    mysql -u "$DB_USER" -p"$DB_PASS" --local-infile=1 "$DB_NAME" <<EOF
LOAD DATA LOCAL INFILE '$GTFS_DIR/trips.txt'
INTO TABLE trips
FIELDS TERMINATED BY ',' 
OPTIONALLY ENCLOSED BY '"'
LINES TERMINATED BY '\n'
IGNORE 1 ROWS;
EOF
    if [ $? -eq 0 ]; then
        echo "✓ trips.txt imported successfully"
    else
        echo "✗ Error importing trips.txt"
    fi
else
    echo "✗ trips.txt not found, skipping..."
fi

# Import stop_times.txt
if [ -f "$GTFS_DIR/stop_times.txt" ]; then
    echo "Importing stop_times.txt..."
    mysql -u "$DB_USER" -p"$DB_PASS" --local-infile=1 "$DB_NAME" <<EOF
LOAD DATA LOCAL INFILE '$GTFS_DIR/stop_times.txt'
INTO TABLE stop_times
FIELDS TERMINATED BY ',' 
OPTIONALLY ENCLOSED BY '"'
LINES TERMINATED BY '\n'
IGNORE 1 ROWS
(trip_id, arrival_time, departure_time, stop_id, stop_sequence, stop_headsign, pickup_type, drop_off_type);
EOF
    if [ $? -eq 0 ]; then
        echo "✓ stop_times.txt imported successfully"
    else
        echo "✗ Error importing stop_times.txt"
    fi
else
    echo "✗ stop_times.txt not found, skipping..."
fi

echo ""
echo "Import process completed!"
echo ""
echo "You can verify the import by running:"
echo "  mysql -u $DB_USER -p$DB_PASS $DB_NAME -e 'SELECT COUNT(*) FROM bamba_stops;'"


