// Package models defines the data types for the worker pool.
package models

import (
	"time"
)

type Worker struct {
	ID            int64     `json:"id"`
	Name          string    `json:"name"`
	Capacity      int       `json:"capacity"`
	Healthy       bool      `json:"healthy"`
	LastHeartbeat time.Time `json:"last_heartbeat"`
	ActiveJobs    int       `json:"active_jobs"`
}

type Job struct {
	ID         int64  `json:"id"`
	Command    string `json:"command"`
	TimeoutSec int    `json:"timeout_sec"`
	Status     string `json:"status"`
	WorkerID   int64  `json:"worker_id"`
	MaxRetries int    `json:"max_retries"`
	Retries    int    `json:"retries"`
	FailReason string `json:"fail_reason"`
}
