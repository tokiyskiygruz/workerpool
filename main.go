package main

import (
	"fmt"
	"net/http"

	"workerpool/handlers"
	"workerpool/worker"
)

func main() {
	http.HandleFunc("/workers/register", handlers.HandleRegister)
	http.HandleFunc("/workers", handlers.HandleWorkers)
	http.HandleFunc("/jobs/submit", handlers.HandleJob)
	http.HandleFunc("/jobs", handlers.HandleJobs)
	http.HandleFunc("/jobs/", handlers.HandleJobStatus)
	http.HandleFunc("/workers/heartbeat/", handlers.HandleHeartBeat)

	go worker.HealthChecker()
	go worker.JobProcessor()

	fmt.Println(http.ListenAndServe(":8080", nil))
}
