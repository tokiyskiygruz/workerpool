// Package worker contains background processing goroutines.
package worker

import (
	"context"
	"fmt"
	"time"

	"workerpool/store"
)

func HealthChecker() {
	ticker := time.NewTicker(10 * time.Second)
	for range ticker.C {
		marked := store.MarkUnhealthyWorkers(30 * time.Second)
		for _, id := range marked {
			fmt.Printf("[health] worker %d marked unhealthy\n", id)
		}
	}
}

func JobProcessor() {
	ticker := time.NewTicker(5 * time.Second)
	for range ticker.C {
		job, w, found := store.FindPendingJobAndWorker()
		if !found {
			continue
		}

		job = store.AssignJob(job, w)
		fmt.Printf("[jobs] assigned job %d to worker %d\n", job.ID, w.ID)

		timeout := time.Duration(job.TimeoutSec) * time.Second
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		done := make(chan bool)
		go func() {
			time.Sleep(3 * time.Second)
			done <- true
		}()

		select {
		case <-done:
			job.Status = "completed"
			fmt.Printf("[jobs] job %d completed\n", job.ID)
		case <-ctx.Done():
			if job.Retries < job.MaxRetries {
				job.Status = "pending"
				job.Retries++
				fmt.Printf("[jobs] job %d timed out, retrying (%d/%d)\n", job.ID, job.Retries, job.MaxRetries)
			} else {
				job.Status = "failed"
				job.FailReason = "timeout"
				fmt.Printf("[jobs] job %d failed: timeout\n", job.ID)
			}
		}

		store.CompleteJob(job)
		cancel()
	}
}
