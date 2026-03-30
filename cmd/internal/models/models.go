// Package models defines the core data structures used throughout the application.
// It includes types for jobs, results, and any other domain models
// needed for the URL probing and authentication logic.
package models

import "time"

type Result struct {
	URL    string
	Status int
	Time   time.Duration
}

type Response struct {
	URL    string `json:"url"`
	Status int    `json:"status"`
	TimeMS int    `json:"time_ms"`
}
