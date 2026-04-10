// Package handlers contains HTTP request handlers.
package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"workerpool/models"
	"workerpool/store"
)

func HandleRegister(w http.ResponseWriter, r *http.Request) {
	var worker models.Worker
	err := json.NewDecoder(r.Body).Decode(&worker)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	switch r.Method {
	case "POST":
		worker = store.RegisterWorker(worker)
		w.WriteHeader(http.StatusCreated)
		if err := json.NewEncoder(w).Encode(worker); err != nil {
			http.Error(w, "failed to encode response", http.StatusInternalServerError)
		}
	}
}

func HandleWorkers(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "GET":
		workers := store.GetAllWorkers()
		if err := json.NewEncoder(w).Encode(workers); err != nil {
			http.Error(w, "failed to encode response", http.StatusInternalServerError)
		}
	}
}

func HandleJob(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "POST":
		var job models.Job
		err := json.NewDecoder(r.Body).Decode(&job)
		if err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}
		job = store.SubmitJob(job)
		w.WriteHeader(http.StatusCreated)
		if err := json.NewEncoder(w).Encode(job); err != nil {
			http.Error(w, "failed to encode response", http.StatusInternalServerError)
		}
	}
}

func HandleJobStatus(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/jobs/")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid job id", http.StatusBadRequest)
		return
	}
	job, ok := store.GetJob(id)
	if !ok {
		http.Error(w, "job not found", http.StatusNotFound)
		return
	}
	if err := json.NewEncoder(w).Encode(job); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
	}
}

func HandleJobs(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "GET":
		jobs := store.GetAllJobs()
		if err := json.NewEncoder(w).Encode(jobs); err != nil {
			http.Error(w, "failed to encode response", http.StatusInternalServerError)
		}
	}
}

func HandleHeartBeat(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/workers/heartbeat/")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "failed to convert string to int", http.StatusBadRequest)
		return
	}
	value, ok := store.UpdateHeartBeat(id)
	if !ok {
		http.Error(w, "worker not found", http.StatusNotFound)
		return
	}
	if err := json.NewEncoder(w).Encode(value); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
	}
}
