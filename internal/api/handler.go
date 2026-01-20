package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"task-queue/internal/db"
	"task-queue/internal/models"
	"time"

	"github.com/google/uuid"
)

// TaskHandler defines the interface for handling HTTP requests related to tasks
// This demonstrates how interfaces enable dependency injection and testing
type TaskHandler interface {
	CreateTask(writer http.ResponseWriter, request *http.Request)
	GetTask(writer http.ResponseWriter, request *http.Request)
	GetPendingTasks(writer http.ResponseWriter, request *http.Request)
}

// Handler contains a pointer to the db and implements the TaskHandler interface
type Handler struct {
	db *sql.DB
}

// function which takes pointer to db and returns a pointer(?) to a new handler
func NewHandler(database *sql.DB) *Handler {
	return &Handler{
		db: database,
	}
}

type CreateTaskRequest struct {
	Type         string          `json:"type"`
	Description  string          `json:"description"`
	Data         json.RawMessage `json:"data"`
	MetaData     json.RawMessage `json:"metadata"`
	ScheduledFor *time.Time      `json:"scheduled_for,omitempty"`
}

type CreateTaskResponse struct {
	ID      string `json:"id"`
	Message string `json:"message"`
}

type GetTasksResponse struct {
	Tasks []*models.Task `json:"tasks"`
	Count int            `json:"count"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

func respondWithJSON(writer http.ResponseWriter, status int, payload interface{}) {
	response, err := json.Marshal(payload)
	if err != nil {
		writer.WriteHeader(http.StatusInternalServerError)
		writer.Write([]byte(`{"error":"Failed to marshal response"}`))
		return
	}

	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)
	writer.Write(response)
}

func respondWithError(writer http.ResponseWriter, statusCode int, message string) {
	respondWithJSON(writer, statusCode, ErrorResponse{Error: message})
}

func (h *Handler) CreateTask(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		respondWithError(writer, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var taskReq CreateTaskRequest
	if err := json.NewDecoder(request.Body).Decode(&taskReq); err != nil {
		respondWithError(writer, http.StatusBadRequest, "Bad Request")
		return
	}

	if len(taskReq.Data) == 0 || taskReq.Type == "" || taskReq.Description == "" {
		respondWithError(writer, http.StatusBadRequest, "Bad Request")
		return
	}

	// pointer to the new task object
	task := &models.Task{
		Type:        taskReq.Type,
		Description: taskReq.Description,
		Data:        taskReq.Data,
		Status:      models.StatusPending,
		RetryCount:  0,
	}

	// Only set MetaData if it's provided and not empty
	if len(taskReq.MetaData) > 0 {
		task.MetaData = taskReq.MetaData
	}

	if taskReq.ScheduledFor != nil {
		task.ScheduledFor = sql.NullTime{
			Time:  *taskReq.ScheduledFor,
			Valid: true,
		}
	}

	// This context can be used to cancel the request after 5 seconds if no response is returned
	ctx, cancel := context.WithTimeout(request.Context(), 5*time.Second)
	defer cancel()

	// pass in the context, the pointer to db and the pointer to the new task object
	if err := db.CreateTask(ctx, h.db, task); err != nil {
		respondWithError(writer, http.StatusInternalServerError, "Error creating task")
		return
	}

	// This is one way to create an object. This is the object itself and not a pointer to it
	var taskRes CreateTaskResponse = CreateTaskResponse{
		ID:      task.ID,
		Message: "Task created successfully",
	}

	respondWithJSON(writer, http.StatusCreated, taskRes)

}

func (h *Handler) GetTask(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		respondWithError(writer, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	// Extract task ID from URL path via slicing
	// URL format: /tasks/{id}
	taskID := request.URL.Path[len("/tasks/"):]
	if taskID == "" {
		respondWithError(writer, http.StatusBadRequest, "Missing task Id")
		return
	}

	if _, err := uuid.Parse(taskID); err != nil {
		respondWithError(writer, http.StatusBadRequest, "Invalid task Id provided")
		return
	}

	ctx, cancel := context.WithTimeout(request.Context(), 5*time.Second)
	defer cancel()

	task, err := db.GetTaskByID(ctx, h.db, taskID)
	if err != nil {
		if err == sql.ErrNoRows {
			respondWithError(writer, http.StatusNotFound, "Task not found")
			return
		}
		respondWithError(writer, http.StatusInternalServerError, "Failed to retrieve task")
		return
	}

	var tasks []*models.Task
	tasks = append(tasks, task)

	respondWithJSON(writer, http.StatusOK, GetTasksResponse{
		Tasks: tasks,
		Count: 1,
	})
}

func (h *Handler) GetPendingTasks(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		respondWithError(writer, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	limitStr := request.URL.Query().Get("limit")
	limit := 10
	if limitStr != "" {
		if parsedLimit, err := strconv.Atoi(limitStr); err == nil && parsedLimit > 0 {
			limit = parsedLimit
		}
	}

	ctx, cancel := context.WithTimeout(request.Context(), 5*time.Second)
	defer cancel()

	tasks, err := db.GetPendingTasks(ctx, h.db, limit)
	if err != nil {
		respondWithError(writer, http.StatusInternalServerError, "Failed to retrieve pending tasks")
		return
	}

	respondWithJSON(writer, http.StatusOK, GetTasksResponse{
		Tasks: tasks,
		Count: len(tasks),
	})
}
