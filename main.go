package main

import (
	"database/sql"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
)


/*
Challenge Description You are tasked with building a simple backend service in Go that manages a collection of "Events". Each Event has the following fields:

id (UUID, primary key)
title (string, max 100 characters)
description (string, optional)
start_time (timestamp)
end_time (timestamp)
created_at (timestamp, auto-set on creation)

Your service should expose a RESTful API with the following endpoints:

Create Event: POST /events

Accepts a JSON payload with title, description, start_time, and end_time.

Validates that title is non-empty and <= 100 characters, start_time is before end_time.

Inserts the event into a PostgreSQL database, generating a UUID for id and setting created_at to current time.

Returns the created event as JSON with HTTP 201 status.

List Events: GET /events

Returns a JSON array of all events ordered by start_time ascending.

Get Event by ID: GET /events/{id}

Returns the event with the specified UUID or 404 if not found.

Additional Requirements

Use idiomatic Go, including proper error handling and concurrency-safe patterns.

Use Go's database/sql package with the lib/pq driver or pgx for PostgreSQL interaction.

Use JSON encoding/decoding with proper struct tags.

Implement input validation and return appropriate HTTP status codes and error messages.

Use context for request handling and database queries.

You do NOT need to implement authentication or Kafka integration for this challenge.

You can assume the PostgreSQL database is accessible and the events table is created with an appropriate schema.

Deliverables

A single Go file or a small project that can be run locally.

Instructions on how to run the service and test the endpoints (e.g., using curl or Postman).

SQL schema for the events table.

external_resources: | External Resources Required*/


type Event struct {
	ID uuid.UUID `json:"id"`
	Title string  `json:"title"`
	Description string  `json:"description"`
	StartTime time.Time `json:"start_time"`
	EndTime time.Time `json:"end_time"`
	CreatedAt time.Time `json:"created_at"`
}

var db *sql.DB

func main() {
	
	pgConn := flag.String("postgres-conn", "postgresql://postgres:postgres@localhost:5432/eventsdb?sslmode=disable", "PostgresSQL")
	flag.Parse()

	var err error
	connStr := *pgConn
	db, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("Error connecting to the database: ", err)
	}

	http.HandleFunc("/events", eventHandler)
	http.HandleFunc("/events/", eventByIDHandler)

	log.Fatal(http.ListenAndServe(":8080", nil))
}


func eventHandler(w http.ResponseWriter, r*http.Request) {
		switch r.Method {
	case "POST":
		createEvent(w, r)
	case "GET":
		listEvents(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func eventByIDHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Path[len("/events/"):] // Extract the event ID from URL
	switch r.Method {
	case "GET":
		getEventByID(w, r, id)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func createEvent(w http.ResponseWriter, r *http.Request) {
	var event Event
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&event); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Input validation
	if event.Title == "" || len(event.Title) > 100 {
		http.Error(w, "Title must be non-empty and at most 100 characters", http.StatusBadRequest)
		return
	}

	if event.StartTime.After(event.EndTime) {
		http.Error(w, "Start time must be before end time", http.StatusBadRequest)
		return
	}

	// Generate UUID for the new event
	event.ID = uuid.New()

	// Insert into database
	event.CreatedAt = time.Now()
	_, err := db.ExecContext(r.Context(),
		`INSERT INTO events (id, title, description, start_time, end_time, created_at) 
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		event.ID, event.Title, event.Description, event.StartTime, event.EndTime, event.CreatedAt)

	if err != nil {
		http.Error(w, fmt.Sprintf("Error inserting event: %v", err), http.StatusInternalServerError)
		return
	}

	// Respond with the created event
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(event)
}


func listEvents(w http.ResponseWriter, r *http.Request) {
	rows, err := db.QueryContext(r.Context(), "SELECT id, title, description, start_time, end_time, created_at FROM events ORDER BY start_time ASC")
	if err != nil {
		http.Error(w, fmt.Sprintf("Error fetching events: %v", err), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var events []Event
	for rows.Next() {
		var event Event
		if err := rows.Scan(&event.ID, &event.Title, &event.Description, &event.StartTime, &event.EndTime, &event.CreatedAt); err != nil {
			http.Error(w, fmt.Sprintf("Error scanning row: %v", err), http.StatusInternalServerError)
			return
		}
		events = append(events, event)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(events)
}

func getEventByID(w http.ResponseWriter, r *http.Request, id string) {
	var event Event
	err := db.QueryRowContext(r.Context(), "SELECT id, title, description, start_time, end_time, created_at FROM events WHERE id = $1", id).
		Scan(&event.ID, &event.Title, &event.Description, &event.StartTime, &event.EndTime, &event.CreatedAt)

	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "Event not found", http.StatusNotFound)
		} else {
			http.Error(w, fmt.Sprintf("Error fetching event: %v", err), http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(event)
}