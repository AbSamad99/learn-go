package db

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	"task-queue/internal/models"

	"github.com/google/uuid"
)

func CreateTask(ctx context.Context, db *sql.DB, task *models.Task) error {
	query := `
		insert into task (
			id, type, description, data, metadata, status,
			retry_count, created_at, updated_at, scheduled_for
		) values ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`

	// Manually defining uuid here as we will need it in the http response
	task.ID = uuid.NewString()
	task.CreatedAt = time.Now()
	task.UpdatedAt = time.Now()

	// Handle MetaData - use nil for nullable jsonb column when empty
	var metadata any
	if len(task.MetaData) > 0 {
		metadata = task.MetaData
	} else {
		metadata = nil
	}

	_, err := db.ExecContext(
		ctx,
		query,
		task.ID,
		task.Type,
		task.Description,
		task.Data,
		metadata,
		task.Status,
		task.RetryCount,
		task.CreatedAt,
		task.UpdatedAt,
		task.ScheduledFor,
	)

	if err != nil {
		log.Printf("error: %v", err)
		return fmt.Errorf("There was an error creating task: %w", err)
	}

	return nil
}

func GetTaskByID(ctx context.Context, db *sql.DB, id string) (*models.Task, error) {
	query := `
		select 
			id, type, description, data, metadata, status, error, retry_count,
			created_at, updated_at, finished_at, scheduled_for, next_retry_at
		from task
		where id = $1
	`
	task := &models.Task{}

	err := db.QueryRowContext(ctx, query, id).Scan(
		&task.ID,
		&task.Type,
		&task.Description,
		&task.Data,
		&task.MetaData,
		&task.Status,
		&task.Error,
		&task.RetryCount,
		&task.CreatedAt,
		&task.UpdatedAt,
		&task.FinishedAt,
		&task.ScheduledFor,
		&task.NextRetryAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("No task with id %s found", id)
	}

	if err != nil {
		return nil, fmt.Errorf("Error fetching task: %w", err)
	}

	return task, nil
}

func GetPendingTasks(ctx context.Context, db *sql.DB, limit int) ([]*models.Task, error) {
	query := `
		select 
			id, type, description, data, metadata, status, error, retry_count,
			created_at, updated_at, finished_at, scheduled_for, next_retry_at
		from task
		where 
			status in ($1, $2)
			and (scheduled_for is null or scheduled_for <= now())
			and (next_retry_at is null or next_retry_at <= now())
		order by created_at asc
		limit $3
	`

	rows, err := db.QueryContext(ctx, query, models.StatusPending, models.StatusRetry, limit)

	if err != nil {
		return nil, fmt.Errorf("Error fetching tasks: %w", err)
	}

	defer rows.Close()

	var tasks []*models.Task
	for rows.Next() {
		task := &models.Task{}
		err := rows.Scan(
			&task.ID,
			&task.Type,
			&task.Description,
			&task.Data,
			&task.MetaData,
			&task.Status,
			&task.Error,
			&task.RetryCount,
			&task.CreatedAt,
			&task.UpdatedAt,
			&task.FinishedAt,
			&task.ScheduledFor,
			&task.NextRetryAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan task: %w", err)
		}
		tasks = append(tasks, task)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating tasks: %w", err)
	}

	return tasks, nil
}

func UpdateTaskStatus(ctx context.Context, db *sql.DB, taskID string, status models.TaskStatus, errorMsg string) error {
	query := `
        UPDATE task
        SET
			status = $1::task_status,
            updated_at = $2,
            error = $3,
            finished_at = CASE WHEN $1::task_status IN ($4::task_status, $5::task_status) THEN NOW() ELSE finished_at END
        WHERE id = $6
    `

	_, err := db.ExecContext(
		ctx,
		query,
		string(status),
		time.Now(),
		sql.NullString{String: errorMsg, Valid: errorMsg != ""},
		string(models.StatusFinished),
		string(models.StatusFailed),
		taskID,
	)

	if err != nil {
		return fmt.Errorf("failed to update task status: %w", err)
	}

	return nil
}

func UpdateTaskForRetry(ctx context.Context, db *sql.DB, taskID string, errorMsg string, nextRetry time.Time) error {
	query := `
        UPDATE task
        SET status = $1,
            updated_at = $2,
            error = $3,
            retry_count = retry_count + 1,
            next_retry_at = $4
        WHERE id = $5
    `

	_, err := db.ExecContext(
		ctx,
		query,
		models.StatusRetry,
		time.Now(),
		errorMsg,
		nextRetry,
		taskID,
	)

	if err != nil {
		return fmt.Errorf("failed to update task for retry: %w", err)
	}

	return nil
}
