package main

import (
	"database/sql"
	"fmt"
	"log"
	"math"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
)

func getDBConfig() (user, pass, host, port, name string) {
	user = os.Getenv("DB_USER")
	if user == "" {
		user = "root"
	}

	pass = os.Getenv("DB_PASS")
	if pass == "" {
		pass = ""
	}

	host = os.Getenv("DB_HOST")
	if host == "" {
		host = "localhost"
	}

	port = os.Getenv("DB_PORT")
	if port == "" {
		port = "3306"
	}

	name = os.Getenv("DB_NAME")
	if name == "" {
		name = "busstops"
	}

	return
}

var db *sql.DB

// Stop represents a bus stop record
type Stop struct {
	StopID        string  `json:"stop_id"`
	StopCode      string  `json:"stop_code"`
	StopName      string  `json:"stop_name"`
	StopLat       float64 `json:"stop_lat"`
	StopLon       float64 `json:"stop_lon"`
	ZoneID        string  `json:"zone_id"`
	LocationType  string  `json:"location_type"`
	ParentStation string  `json:"parent_station"`
	StopRegion    string  `json:"stop_region"`
}

// Bus represents a bus number
type Bus struct {
	BusNumber string `json:"bus_number"`
}

// Arrival represents an arrival time
type Arrival struct {
	ArrivalTime string `json:"arrival_time"`
	Direction   string `json:"direction,omitempty"`
}

func initDB() {
	var err error
	user, pass, host, port, name := getDBConfig()
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		user, pass, host, port, name)

	db, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	if err = db.Ping(); err != nil {
		log.Fatal("Failed to ping database:", err)
	}

	log.Println("Database connection established")
}

func main() {
	// Initialize database connection
	initDB()
	defer db.Close()

	// Set Gin to release mode for production
	gin.SetMode(gin.ReleaseMode)

	// Create Gin router
	r := gin.Default()

	// Configure CORS to allow frontend access
	config := cors.DefaultConfig()
	config.AllowAllOrigins = true
	config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	config.AllowHeaders = []string{"Origin", "Content-Type", "Content-Length", "Accept-Encoding", "X-CSRF-Token", "Authorization"}
	r.Use(cors.New(config))

	// Serve static files
	r.Static("/static", "./static")
	r.StaticFile("/", "./static/index.html")

	// API routes
	api := r.Group("/api")
	{
		api.GET("/regions", getRegions)
		api.GET("/stops", getStops)
		api.GET("/buses", getBuses)
		api.GET("/nearest", getNearestStop)
		api.GET("/arrivals", getArrivals)
	}

	// Get port from environment or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

// getRegions returns all distinct regions from the database
func getRegions(c *gin.Context) {
	query := `SELECT DISTINCT stop_region FROM bamba_stops WHERE stop_region IS NOT NULL AND stop_region != '' ORDER BY stop_region`
	rows, err := db.Query(query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var regions []string
	for rows.Next() {
		var region string
		if err := rows.Scan(&region); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		regions = append(regions, region)
	}

	c.JSON(http.StatusOK, gin.H{"regions": regions})
}

// getStops returns all bus stops for a selected region
func getStops(c *gin.Context) {
	region := c.Query("region")
	if region == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "region parameter is required"})
		return
	}

	query := `SELECT stop_id, stop_code, stop_name, stop_lat, stop_lon, zone_id, location_type, parent_station, stop_region 
			  FROM bamba_stops 
			  WHERE stop_region = ? 
			  ORDER BY stop_name`
	rows, err := db.Query(query, region)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var stops []Stop
	for rows.Next() {
		var stop Stop
		var stopLat, stopLon, locationType, parentStation sql.NullString
		err := rows.Scan(&stop.StopID, &stop.StopCode, &stop.StopName, &stopLat, &stopLon,
			&stop.ZoneID, &locationType, &parentStation, &stop.StopRegion)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		if locationType.Valid {
			stop.LocationType = locationType.String
		}
		if parentStation.Valid {
			stop.ParentStation = parentStation.String
		}

		if stopLat.Valid {
			stop.StopLat, _ = strconv.ParseFloat(stopLat.String, 64)
		}
		if stopLon.Valid {
			stop.StopLon, _ = strconv.ParseFloat(stopLon.String, 64)
		}

		stops = append(stops, stop)
	}

	c.JSON(http.StatusOK, gin.H{"stops": stops})
}

// getBuses returns sorted list of bus numbers for a given stop
func getBuses(c *gin.Context) {
	stopName := c.Query("stop")
	if stopName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "stop parameter is required"})
		return
	}

	query := `
		SELECT DISTINCT bus_number
		FROM (
			SELECT 
				COALESCE(r.route_short_name, r.route_long_name) as bus_number
			FROM bamba_stops s
			JOIN stop_times st ON s.stop_id = st.stop_id
			JOIN trips t ON st.trip_id = t.trip_id
			JOIN routes r ON t.route_id = r.route_id
			WHERE s.stop_name = ?
		) as bus_list
		ORDER BY 
			CASE 
				WHEN bus_number REGEXP '^[0-9]+$' 
				THEN CAST(bus_number AS UNSIGNED)
				ELSE 999999
			END,
			bus_number
	`

	rows, err := db.Query(query, stopName)
	if err != nil {
		log.Printf("Query error for stop '%s': %v", stopName, err)
		c.JSON(http.StatusOK, gin.H{"buses": []string{}})
		return
	}
	defer rows.Close()

	var buses []string
	for rows.Next() {
		var busNumber sql.NullString
		if err := rows.Scan(&busNumber); err != nil {
			log.Printf("Scan error for stop '%s': %v", stopName, err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if busNumber.Valid && busNumber.String != "" {
			buses = append(buses, busNumber.String)
		}
	}

	if err := rows.Err(); err != nil {
		log.Printf("Rows error for stop '%s': %v", stopName, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	log.Printf("Found %d buses for stop '%s'", len(buses), stopName)

	sortedBuses := sortBuses(buses)

	c.JSON(http.StatusOK, gin.H{"buses": sortedBuses})
}

func sortBuses(buses []string) []string {
	if len(buses) == 0 {
		return buses
	}

	type busSortKey struct {
		numericPart int
		alphaPart   string
		isNumeric   bool
		original    string
	}

	var busKeys []busSortKey

	for _, bus := range buses {
		bus = strings.TrimSpace(bus)
		key := busSortKey{original: bus}

		if num, err := strconv.Atoi(bus); err == nil {
			key.isNumeric = true
			key.numericPart = num
		} else {
			re := strings.NewReplacer(" ", "")
			bus = re.Replace(bus)
			alphaIdx := len(bus)
			for i, r := range bus {
				if r < '0' || r > '9' {
					alphaIdx = i
					break
				}
			}
			if alphaIdx > 0 {
				num, err := strconv.Atoi(bus[:alphaIdx])
				if err == nil {
					key.numericPart = num
					key.alphaPart = bus[alphaIdx:]
				}
			}
			key.isNumeric = false
		}
		busKeys = append(busKeys, key)
	}

	sort.Slice(busKeys, func(i, j int) bool {
		if busKeys[i].isNumeric && busKeys[j].isNumeric {
			return busKeys[i].numericPart < busKeys[j].numericPart
		}
		if busKeys[i].isNumeric && !busKeys[j].isNumeric {
			return true
		}
		if !busKeys[i].isNumeric && busKeys[j].isNumeric {
			return false
		}
		if busKeys[i].numericPart != busKeys[j].numericPart {
			return busKeys[i].numericPart < busKeys[j].numericPart
		}
		return busKeys[i].alphaPart < busKeys[j].alphaPart
	})

	result := make([]string, len(busKeys))
	for i, key := range busKeys {
		result[i] = key.original
	}

	return result
}

// getNearestStop returns the nearest bus stop to given coordinates
func getNearestStop(c *gin.Context) {
	latStr := c.Query("lat")
	lngStr := c.Query("lng")

	lat, err := strconv.ParseFloat(latStr, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid lat parameter"})
		return
	}

	lng, err := strconv.ParseFloat(lngStr, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid lng parameter"})
		return
	}

	query := `SELECT stop_id, stop_code, stop_name, stop_lat, stop_lon, zone_id, location_type, parent_station, stop_region 
			  FROM bamba_stops 
			  WHERE stop_lat IS NOT NULL AND stop_lat != '' AND stop_lon IS NOT NULL AND stop_lon != ''`
	rows, err := db.Query(query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var nearestStop Stop
	minDistance := math.MaxFloat64

	for rows.Next() {
		var stop Stop
		var stopLat, stopLon sql.NullString
		err := rows.Scan(&stop.StopID, &stop.StopCode, &stop.StopName, &stopLat, &stopLon,
			&stop.ZoneID, &stop.LocationType, &stop.ParentStation, &stop.StopRegion)
		if err != nil {
			continue
		}

		if !stopLat.Valid || !stopLon.Valid {
			continue
		}

		stop.StopLat, _ = strconv.ParseFloat(stopLat.String, 64)
		stop.StopLon, _ = strconv.ParseFloat(stopLon.String, 64)

		distance := haversineDistance(lat, lng, stop.StopLat, stop.StopLon)
		if distance < minDistance {
			minDistance = distance
			nearestStop = stop
		}
	}

	if nearestStop.StopID == "" {
		c.JSON(http.StatusNotFound, gin.H{"error": "no stops found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"stop": nearestStop})
}

// haversineDistance calculates the distance between two coordinates in kilometers
func haversineDistance(lat1, lon1, lat2, lon2 float64) float64 {
	const R = 6371

	dLat := (lat2 - lat1) * math.Pi / 180
	dLon := (lon2 - lon1) * math.Pi / 180

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*math.Pi/180)*math.Cos(lat2*math.Pi/180)*
			math.Sin(dLon/2)*math.Sin(dLon/2)

	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return R * c
}

// getArrivals returns the next 5 arrival times for a bus at a stop
func getArrivals(c *gin.Context) {
	stopName := c.Query("stop")
	busNumber := c.Query("bus")

	if stopName == "" || busNumber == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "stop and bus parameters are required"})
		return
	}

	query := `
		SELECT st.arrival_time, COALESCE(t.trip_headsign, '') as direction
		FROM bamba_stops s
		JOIN stop_times st ON s.stop_id = st.stop_id
		JOIN trips t ON st.trip_id = t.trip_id
		JOIN routes r ON t.route_id = r.route_id
		WHERE s.stop_name = ? 
		  AND (r.route_short_name = ? OR r.route_long_name = ?)
		  AND st.arrival_time IS NOT NULL
		  AND st.arrival_time != ''
		ORDER BY 
			CASE 
				WHEN CAST(SUBSTRING_INDEX(st.arrival_time, ':', 1) AS UNSIGNED) >= 24 THEN 1
				ELSE 0
			END,
			st.arrival_time
	`

	rows, err := db.Query(query, stopName, busNumber, busNumber)
	if err != nil {
		log.Printf("Query error: %v", err)
		c.JSON(http.StatusOK, gin.H{"arrivals": []Arrival{}})
		return
	}
	defer rows.Close()

	var arrivals []Arrival
	now := time.Now()

	for rows.Next() {
		var arrivalTime sql.NullString
		var direction sql.NullString
		if err := rows.Scan(&arrivalTime, &direction); err != nil {
			continue
		}

		if !arrivalTime.Valid {
			continue
		}

		arrival := Arrival{
			ArrivalTime: arrivalTime.String,
		}

		if direction.Valid {
			arrival.Direction = direction.String
		}

		arrivals = append(arrivals, arrival)
	}

	// Filter and format arrivals to show next 5
	// Handle next-day arrivals
	filteredArrivals := filterNextArrivals(arrivals, now)
	if len(filteredArrivals) > 5 {
		filteredArrivals = filteredArrivals[:5]
	}

	c.JSON(http.StatusOK, gin.H{"arrivals": filteredArrivals})
}

func filterNextArrivals(arrivals []Arrival, currentTime time.Time) []Arrival {
	if len(arrivals) == 0 {
		return arrivals
	}

	currentTimeStr := currentTime.Format("15:04:05")
	var todayFuture []Arrival
	var todayPast []Arrival
	var nextDayTimes []Arrival

	for _, arrival := range arrivals {
		timeStr := arrival.ArrivalTime
		parts := strings.Split(timeStr, ":")
		if len(parts) != 3 {
			continue
		}

		hours, err := strconv.Atoi(parts[0])
		if err != nil {
			continue
		}

		if hours >= 24 {
			normalizedHours := hours % 24
			normalizedTime := fmt.Sprintf("%02d:%s:%s", normalizedHours, parts[1], parts[2])
			nextDayTimes = append(nextDayTimes, Arrival{
				ArrivalTime: normalizedTime,
				Direction:   arrival.Direction,
			})
		} else if timeStr >= currentTimeStr {
			todayFuture = append(todayFuture, arrival)
		} else {
			todayPast = append(todayPast, arrival)
		}
	}

	sort.Slice(todayFuture, func(i, j int) bool {
		return todayFuture[i].ArrivalTime < todayFuture[j].ArrivalTime
	})
	sort.Slice(todayPast, func(i, j int) bool {
		return todayPast[i].ArrivalTime < todayPast[j].ArrivalTime
	})
	sort.Slice(nextDayTimes, func(i, j int) bool {
		return nextDayTimes[i].ArrivalTime < nextDayTimes[j].ArrivalTime
	})

	result := append(todayFuture, todayPast...)
	result = append(result, nextDayTimes...)

	if len(result) > 5 {
		result = result[:5]
	}

	return result
}
