package models

import (
	"database/sql"
	"time"
)

type TaskStatus string

const (
	StatusPending    TaskStatus = "PENDING"
	StatusProcessing TaskStatus = "PROCESSING"
	StatusFinished   TaskStatus = "FINISHED"
	StatusRetry      TaskStatus = "RETRY"
	StatusFailed     TaskStatus = "FAILED"
)

type Task struct {
	Id           string         `json:"id" db:"id"`
	Type         string         `json:"type" db:"type"`
	Description  string         `json:"description" db:"description"`
	Data         []byte         `json:"data" db:"data"`
	MetaData     []byte         `json:"metadata" db:"metadata"`
	Status       TaskStatus     `json:"status" db:"status"`
	Error        sql.NullString `json:"error" db:"error"`
	RetryCount   int            `json:"retry_count" db:"retry_count"`
	CreatedAt    time.Time      `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at" db:"updated_at"`
	FinishedAt   sql.NullTime   `json:"finished_at,omitempty" db:"finished_at"`
	ScheduledFor sql.NullTime   `json:"scheduled_for,omitempty" db:"scheduled_for"`
	NextRetryAt  sql.NullTime   `json:"next_retry_at,omitempty" db:"next_retry_at"`
}

func (t Task) isRetryAble() bool {
	return t.Status == StatusRetry && t.RetryCount < 3
}

func (t Task) isProcessable() bool {
	if t.Status != StatusPending && t.Status != StatusRetry {
		return false
	}

	if t.ScheduledFor.Valid && time.Now().Before(t.ScheduledFor.Time) {
		return false
	}

	if t.NextRetryAt.Valid && time.Now().Before(t.NextRetryAt.Time) {
		return false
	}

	return true
}
