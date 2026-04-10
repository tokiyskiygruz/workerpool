// Package store manages data storage and access.
package store

import (
	"sync"
	"time"

	"workerpool/models"
)

var (
	workerMap    = make(map[int64]models.Worker)
	jobMap       = make(map[int64]models.Job)
	mu           sync.Mutex
	nextWorkerID int64 = 1
	nextJobID    int64 = 1
)

func RegisterWorker(worker models.Worker) models.Worker {
	mu.Lock()
	worker.ID = nextWorkerID
	worker.Healthy = true
	worker.LastHeartbeat = time.Now()
	nextWorkerID++
	workerMap[worker.ID] = worker
	mu.Unlock()
	return worker
}

func GetAllWorkers() []models.Worker {
	var workers []models.Worker
	mu.Lock()
	for _, worker := range workerMap {
		workers = append(workers, worker)
	}
	mu.Unlock()
	return workers
}

func UpdateHeartBeat(id int64) (models.Worker, bool) {
	mu.Lock()
	value, ok := workerMap[id]
	if !ok {
		mu.Unlock()
		return value, false
	}
	value.LastHeartbeat = time.Now()
	workerMap[id] = value
	mu.Unlock()
	return value, true
}

func SubmitJob(job models.Job) models.Job {
	mu.Lock()
	job.ID = nextJobID
	job.Status = "pending"
	jobMap[job.ID] = job
	nextJobID++
	mu.Unlock()
	return job
}

func GetAllJobs() []models.Job {
	var jobs []models.Job
	mu.Lock()
	for _, job := range jobMap {
		jobs = append(jobs, job)
	}
	mu.Unlock()
	return jobs
}

func GetJob(id int64) (models.Job, bool) {
	mu.Lock()
	job, ok := jobMap[id]
	mu.Unlock()
	return job, ok
}

func MarkUnhealthyWorkers(maxAge time.Duration) []int64 {
	var marked []int64
	mu.Lock()
	for id, worker := range workerMap {
		if time.Since(worker.LastHeartbeat) > maxAge {
			worker.Healthy = false
			workerMap[id] = worker
			marked = append(marked, id)
		}
	}
	mu.Unlock()
	return marked
}

func FindPendingJobAndWorker() (models.Job, models.Worker, bool) {
	var findJob models.Job
	var findWorker models.Worker

	mu.Lock()
	for _, job := range jobMap {
		if job.Status == "pending" {
			findJob = job
			break
		}
	}
	for _, worker := range workerMap {
		if worker.Healthy && worker.ActiveJobs < worker.Capacity {
			findWorker = worker
			break
		}
	}
	mu.Unlock()

	if findJob.ID == 0 || findWorker.ID == 0 {
		return findJob, findWorker, false
	}
	return findJob, findWorker, true
}

func AssignJob(job models.Job, worker models.Worker) models.Job {
	mu.Lock()
	job.Status = "running"
	job.WorkerID = worker.ID
	w := workerMap[worker.ID]
	w.ActiveJobs++
	workerMap[worker.ID] = w
	jobMap[job.ID] = job
	mu.Unlock()
	return job
}

func CompleteJob(job models.Job) {
	mu.Lock()
	w := workerMap[job.WorkerID]
	w.ActiveJobs--
	workerMap[job.WorkerID] = w
	jobMap[job.ID] = job
	mu.Unlock()
}
