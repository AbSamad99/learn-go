package worker

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"task-queue/internal/db"
	"task-queue/internal/models"
)

// TaskWorker defines the interface for processing tasks
// This demonstrates interface definition - any type implementing Start() and Stop() satisfies this interface
type TaskWorker interface {
	Start()
	Stop()
}

// Worker represents a single worker that processes tasks
// Worker implements the TaskWorker interface
type Worker struct {
	id          int
	db          *sql.DB
	taskChannel chan *models.Task
	quit        chan bool
}

// NewWorker creates a new worker
func NewWorker(id int, db *sql.DB, channel chan *models.Task) *Worker {
	return &Worker{
		id:          id,
		db:          db,
		taskChannel: channel,
		quit:        make(chan bool),
	}
}

// Start begins processing tasks
func (worker *Worker) Start() {
	// new go routine which runs in the background
	go func() {
		// infinite loop
		for {
			// wait on all (i.e, both TaskChannel and Quit at the same time)
			select {
			case task := <-worker.taskChannel: // Recieve a task from the TaskChannel
				worker.ProcessTask((task))

			case <-worker.quit: // Recieve true from the quit channel
				log.Printf("Worker %d stopping", worker.id)
				// this return statements stops the goroutine
				return
			}
		}
	}()
}

// Stop signals the worker to stop
func (w *Worker) Stop() {
	w.quit <- true // send true to the quit channel so the worker stops
}

// ProcessTask handles the actual task processing
func (w *Worker) ProcessTask(task *models.Task) {
	log.Printf("Worker %d processing task %s (type: %s)", w.id, task.ID, task.Type)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	err := db.UpdateTaskStatus(ctx, w.db, task.ID, models.StatusProcessing, "")
	if err != nil {
		log.Printf("Worker %d failed to update task %s to processing: %v", w.id, task.ID, err)
		return
	}

	err = w.executeTask(ctx, task)

	if err != nil {
		w.HandleTaskError(ctx, task, err)
	} else {
		w.HandleTaskSuccess(ctx, task)
	}

}

// executeTask performs the actual work based on task type
func (w *Worker) executeTask(ctx context.Context, task *models.Task) error {
	var taskData map[string]interface{}
	if err := json.Unmarshal(task.Data, &taskData); err != nil {
		return fmt.Errorf("failed to parse task data: %w", err)
	}

	switch task.Type {
	case "email":
		w.sendEmail(ctx, taskData)
	case "report":
		w.generateReport(ctx, taskData)
	case "process":
		w.processData(ctx, taskData)
	default:
		return fmt.Errorf("Unknown task type: %s", task.Type)
	}

	return nil
}

// sendEmail simulates sending an email
func (w *Worker) sendEmail(ctx context.Context, data map[string]interface{}) error {
	to, ok := data["to"].(string)
	if !ok {
		return fmt.Errorf("invalid 'to' field in email task")
	}

	subject, _ := data["subject"].(string)

	log.Printf("Worker %d: Sending email to %s with subject '%s'", w.id, to, subject)

	// Simulate work
	time.Sleep(2 * time.Second)

	// In a real application, you'd call an email service here
	// For now, we just simulate success
	log.Printf("Worker %d: Email sent successfully to %s", w.id, to)

	return nil
}

// generateReport simulates generating a report
func (w *Worker) generateReport(ctx context.Context, data map[string]interface{}) error {
	reportType, ok := data["type"].(string)
	if !ok {
		return fmt.Errorf("invalid 'type' field in report task")
	}

	log.Printf("Worker %d: Generating %s report", w.id, reportType)

	// Simulate work
	time.Sleep(3 * time.Second)

	log.Printf("Worker %d: Report generated successfully", w.id)

	return nil
}

// processData simulates data processing
func (w *Worker) processData(ctx context.Context, data map[string]interface{}) error {
	records, ok := data["records"].(float64) // JSON numbers are float64
	if !ok {
		return fmt.Errorf("invalid 'records' field in data processing task")
	}

	log.Printf("Worker %d: Processing %v records", w.id, records)

	// Simulate work
	time.Sleep(4 * time.Second)

	log.Printf("Worker %d: Data processing completed", w.id)

	return nil
}

// HandleTaskError handles task execution failure
func (w *Worker) HandleTaskError(ctx context.Context, task *models.Task, err error) {
	log.Printf("Worker %d: Task %s failed: %v", w.id, task.ID, err)

	task.RetryCount++

	var newStatus models.TaskStatus
	if task.RetryCount < 3 {
		// Task can be retried
		newStatus = models.StatusRetry

		// Calculate next retry time with exponential backoff
		backoffDuration := time.Duration(task.RetryCount*task.RetryCount) * time.Minute
		nextRetry := time.Now().Add(backoffDuration)

		log.Printf("Worker %d: Task %s will retry in %v (attempt %d/3)",
			w.id, task.ID, backoffDuration, task.RetryCount)

		// Update with retry info
		updateErr := db.UpdateTaskForRetry(ctx, w.db, task.ID, err.Error(), nextRetry)
		if updateErr != nil {
			log.Printf("Worker %d: Failed to update task for retry: %v", w.id, updateErr)
		}
	} else {
		// Task has failed permanently
		newStatus = models.StatusFailed
		log.Printf("Worker %d: Task %s failed permanently after 3 attempts", w.id, task.ID)

		updateErr := db.UpdateTaskStatus(ctx, w.db, task.ID, newStatus, err.Error())
		if updateErr != nil {
			log.Printf("Worker %d: Failed to update task status: %v", w.id, updateErr)
		}
	}
}

// HandleTaskSuccess handles successful task execution
func (w *Worker) HandleTaskSuccess(ctx context.Context, task *models.Task) {
	log.Printf("Worker %d: Task %s completed successfully", w.id, task.ID)

	err := db.UpdateTaskStatus(ctx, w.db, task.ID, models.StatusFinished, "")
	if err != nil {
		log.Printf("Worker %d: Failed to update task status: %v", w.id, err)
	}
}
