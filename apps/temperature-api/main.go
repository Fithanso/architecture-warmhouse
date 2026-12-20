package main

import (
	"encoding/json"
	"log"
	"math/rand/v2"
	"net/http"
	"sync"
	"time"
)

var rooms = map[string]string{
	"1": "Living Room",
	"2": "Bedroom",
	"3": "Kitchen",
}

type reading struct {
	SensorID    string    `json:"sensor_id"`
	SensorType  string    `json:"sensor_type"`
	Location    string    `json:"location"`
	Value       float64   `json:"value"`
	Unit        string    `json:"unit"`
	Status      string    `json:"status"`
	Timestamp   time.Time `json:"timestamp"`
	Description string    `json:"description"`
}

type simulator struct {
	mu   sync.Mutex
	last map[string]int
}

func (s *simulator) temperature(id string) float64 {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Храним десятые доли градуса, чтобы показание датчика не повторялось подряд.
	value := 180 + rand.IntN(81)
	for value == s.last[id] {
		value = 180 + rand.IntN(81)
	}
	s.last[id] = value
	return float64(value) / 10
}

func (s *simulator) serveTemperature(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	location := r.URL.Query().Get("location")
	if id != "" {
		location = rooms[id]
	} else {
		id = "0"
		for key, room := range rooms {
			if room == location {
				id = key
				break
			}
		}
	}
	if location == "" {
		location = "Unknown"
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(reading{
		SensorID: id, SensorType: "temperature", Location: location,
		Value: s.temperature(id), Unit: "°C", Status: "active",
		Timestamp: time.Now().UTC(), Description: "Room temperature",
	})
}

func main() {
	s := simulator{last: make(map[string]int)}
	http.HandleFunc("GET /temperature", s.serveTemperature)
	http.HandleFunc("GET /temperature/{id}", s.serveTemperature)
	log.Fatal(http.ListenAndServe(":8081", nil))
}
