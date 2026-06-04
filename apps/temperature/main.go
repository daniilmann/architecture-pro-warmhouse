package main

import (
	"encoding/json"
	"log"
	"math"
	"math/rand"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

type temperatureResponse struct {
	Value       float64   `json:"value"`
	Unit        string    `json:"unit"`
	Timestamp   time.Time `json:"timestamp"`
	Location    string    `json:"location"`
	Status      string    `json:"status"`
	SensorID    string    `json:"sensor_id"`
	SensorType  string    `json:"sensor_type"`
	Description string    `json:"description"`
}

func main() {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	rngMu := &sync.Mutex{}

	mux := http.NewServeMux()
	mux.HandleFunc("/temperature", temperatureHandler(rng, rngMu))
	mux.HandleFunc("/temperature/", temperatureHandler(rng, rngMu))

	addr := getEnv("PORT", ":8081")
	log.Printf("temperature service listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("temperature service stopped: %v", err)
	}
}

func temperatureHandler(rng *rand.Rand, rngMu *sync.Mutex) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		location, sensorID := resolveLocationAndSensorID(r)
		writeJSON(w, temperatureResponse{
			Value:       randomTemperature(rng, rngMu),
			Unit:        "celsius",
			Timestamp:   time.Now().UTC(),
			Location:    location,
			Status:      "ok",
			SensorID:    sensorID,
			SensorType:  "temperature",
			Description: "Random temperature value",
		})
	}
}

func resolveLocationAndSensorID(r *http.Request) (string, string) {
	query := r.URL.Query()
	location := query.Get("location")
	sensorID := query.Get("sensor_id")
	if sensorID == "" {
		sensorID = query.Get("sensorId")
	}
	if sensorID == "" {
		sensorID = sensorIDFromPath(r.URL.Path)
	}

	if location == "" {
		location = locationBySensorID(sensorID)
	}

	if sensorID == "" {
		sensorID = sensorIDByLocation(location)
	}

	return location, sensorID
}

func sensorIDFromPath(path string) string {
	const prefix = "/temperature/"
	if !strings.HasPrefix(path, prefix) {
		return ""
	}

	return strings.TrimPrefix(path, prefix)
}

func locationBySensorID(sensorID string) string {
	switch sensorID {
	case "1":
		return "Living Room"
	case "2":
		return "Bedroom"
	case "3":
		return "Kitchen"
	default:
		return "Unknown"
	}
}

func sensorIDByLocation(location string) string {
	switch location {
	case "Living Room":
		return "1"
	case "Bedroom":
		return "2"
	case "Kitchen":
		return "3"
	default:
		return "0"
	}
}

func randomTemperature(rng *rand.Rand, rngMu *sync.Mutex) float64 {
	rngMu.Lock()
	defer rngMu.Unlock()

	value := -30 + rng.Float64()*60
	return math.Round(value*10) / 10
}

func writeJSON(w http.ResponseWriter, response temperatureResponse) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("write response: %v", err)
	}
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
