package worker

import (
	"context"
	"database/sql"
	"log"
	"sync"
	"time"

	"task-queue/internal/db"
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
	wg           sync.WaitGroup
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
		log.Printf("Failed to fetch pending tasks: %v", err)
		return
	}

	if len(tasks) == 0 {
		return
	}

	log.Printf("Found %d pending task(s)", len(tasks))

	// Send tasks to workers
	for _, task := range tasks {
		select {
		case p.taskChannel <- task:
			// Task sent to channel successfully
		default:
			// Channel is full, task will be picked up in next poll
			log.Printf("Task channel full, task %s will be retried later", task.ID)
		}
	}
}

// fetchTasks continuously polls the database for pending tasks
func (p *Pool) fetchTasks() {
	defer p.wg.Done()

	ticker := time.NewTicker(p.pollInterval)
	defer ticker.Stop()

	log.Printf("Task fetcher started (polling every %v)", p.pollInterval)

	for {
		select {
		case <-ticker.C:
			// Time to check for new tasks
			p.pollForTasks()

		case <-p.quit:
			// Received quit signal
			log.Println("Task fetcher stopping")
			return
		}
	}
}

// Start begins the worker pool
func (p *Pool) Start() {
	log.Printf("Starting worker pool with %d workers", len(p.workers))

	// Start all workers
	for _, worker := range p.workers {
		worker.Start()
	}

	// Start task fetcher go routine
	p.wg.Add(1)
	go p.fetchTasks()

	log.Println("Worker pool started")
}

// Stop gracefully shuts down the worker pool
func (p *Pool) Stop() {
	log.Println("Stopping worker pool...")

	// Signal task fetcher to stop
	p.quit <- true

	// Wait for task fetcher to finish
	p.wg.Wait()

	// Stop all workers
	for _, worker := range p.workers {
		worker.Stop()
	}

	// Close task channel
	close(p.taskChannel)

	log.Println("Worker pool stopped")
}
