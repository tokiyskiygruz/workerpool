# Worker Pool

A concurrent worker pool HTTP server built in Go.
Workers register, receive jobs, and report health via
heartbeats. Jobs are assigned to healthy workers with
capacity, executed with timeouts, and retried on failure.

## Features

- Worker registration with capacity limits
- Heartbeat-based health monitoring
- Automatic job assignment to healthy workers
- Job execution with configurable timeouts
- Retry logic for failed jobs
- Background health checker and job processor

## API

### Workers

```bash
# Register a worker
curl -X POST localhost:8080/workers/register \
  -d '{"name":"worker-1","capacity":3}'

# List all workers
curl localhost:8080/workers

# Send heartbeat
curl -X POST localhost:8080/workers/heartbeat/1
```

### Jobs

```bash
# Submit a job
curl -X POST localhost:8080/jobs/submit \
  -d '{"command":"build","timeout_sec":10,"max_retries":2}'

# List all jobs
curl localhost:8080/jobs

# Get job by ID
curl localhost:8080/jobs/1
```

## Project Structure

```text
workerpool/
├── main.go           - Entry point, routes, starts background workers
├── models/           - Data types (Worker, Job)
├── store/            - In-memory storage with mutex-protected access
├── handlers/         - HTTP request handlers
└── worker/           - Background goroutines (health checker, job processor)
```

## Run

```bash
go run .
```

Server starts on `:8080`.

## How It Works

1. Register workers with a name and capacity
2. Submit jobs with a command, timeout, and retry count
3. Job processor (background) assigns pending jobs to
   healthy workers with available capacity
4. If a job exceeds its timeout, it retries up to
   `max_retries` times before marking as failed
5. Health checker (background) marks workers as
   unhealthy if no heartbeat is received within
   30 seconds
