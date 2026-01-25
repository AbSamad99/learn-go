package worker

import (
	"context"
	"database/sql"
	"sync"
	"time"

	"task-queue/internal/db"
	"task-queue/internal/logger"
	"task-queue/internal/models"
)

// WorkerPool defines the interface for managing a pool of workers
// This demonstrates interface composition - combining multiple responsibilities
type WorkerPool interface {
	Start()
	Stop()
}

// Pool manages a pool of workers
// Pool implements the WorkerPool interface
type Pool struct {
	workers      []*Worker
	taskChannel  chan *models.Task
	db           *sql.DB
	pollInterval time.Duration
	wg   sync.WaitGroup // tracks running goroutines for graceful shutdown
	quit         chan bool
}

// NewPool creates a new worker pool
func NewPool(poolSize int, database *sql.DB, pollInterval time.Duration) *Pool {
	taskChannel := make(chan *models.Task, 2*poolSize)

	pool := &Pool{
		workers:      make([]*Worker, poolSize),
		taskChannel:  taskChannel,
		db:           database,
		pollInterval: pollInterval,
		quit:         make(chan bool),
	}

	for i := range poolSize {
		pool.workers[i] = NewWorker(i, database, taskChannel)
	}

	return pool
}

// pollForTasks fetches pending tasks from the database
func (p *Pool) pollForTasks() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Fetch pending tasks
	tasks, err := db.GetPendingTasks(ctx, p.db, len(p.workers)*2)
	if err != nil {
		logger.Log.Error().Err(err).Msg("Failed to fetch pending tasks")
		return
	}

	if len(tasks) == 0 {
		return
	}

	logger.Log.Info().Int("count", len(tasks)).Msg("Found pending tasks")

	// Send tasks to workers
	for _, task := range tasks {
		select {
		case p.taskChannel <- task:
			// Task sent to channel successfully
		default:
			// Channel is full, task will be picked up in next poll
			logger.Log.Warn().Str("task_id", task.ID).Msg("Task channel full, task will be retried later")
		}
	}
}

// fetchTasks continuously polls the database for pending tasks
func (p *Pool) fetchTasks() {
	// Signal that this goroutine is done when the function exits.
	// This decrements the WaitGroup counter, allowing wg.Wait() to unblock.
	defer p.wg.Done()

	ticker := time.NewTicker(p.pollInterval)
	defer ticker.Stop()

	logger.Log.Info().Dur("poll_interval", p.pollInterval).Msg("Task fetcher started")

	for {
		select {
		case <-ticker.C:
			// Time to check for new tasks
			p.pollForTasks()

		case <-p.quit:
			// Received quit signal
			logger.Log.Info().Msg("Task fetcher stopping")
			return
		}
	}
}

// Start begins the worker pool
func (p *Pool) Start() {
	logger.Log.Info().Int("worker_count", len(p.workers)).Msg("Starting worker pool")

	// Start all workers
	for _, worker := range p.workers {
		worker.Start()
	}

	// Start task fetcher goroutine.
	// Add(1) increments the WaitGroup counter to track this goroutine.
	// This must be called BEFORE starting the goroutine, not inside it.
	p.wg.Add(1)
	go p.fetchTasks()

	logger.Log.Info().Msg("Worker pool started")
}

// Stop gracefully shuts down the worker pool
func (p *Pool) Stop() {
	logger.Log.Info().Msg("Stopping worker pool...")

	// Signal task fetcher to stop
	p.quit <- true

	// Block until all tracked goroutines call wg.Done().
	// This ensures fetchTasks has fully exited before we stop workers
	// and close channels, preventing race conditions or panics.
	p.wg.Wait()

	// Stop all workers
	for _, worker := range p.workers {
		worker.Stop()
	}

	// Close task channel
	close(p.taskChannel)

	logger.Log.Info().Msg("Worker pool stopped")
}
