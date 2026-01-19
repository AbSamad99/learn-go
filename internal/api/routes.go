package api

import "net/http"

func SetupRoutes(h *Handler) *http.ServeMux {
	mux := http.NewServeMux()

	// Note: Go's mux matches the longest pattern first, which is why we should be careful how we
	// define sequence of routes
	mux.HandleFunc("/tasks/pending", h.GetPendingTasks)
	mux.HandleFunc("/tasks/", h.GetTask)
	mux.HandleFunc("/tasks", h.CreateTask)

	return mux
}
