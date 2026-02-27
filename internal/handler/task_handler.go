package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/vladimirraz/todo-api/internal/service"
)

type TaskHandler struct {
	service *service.TaskService
}

func NewTaskHandler(service *service.TaskService) *TaskHandler {
	return &TaskHandler{service: service}
}

// Handler для /tasks и /tasks/{id}
func (h *TaskHandler) Tasks(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path

	// Если путь содержит ID, обрабатываем конкретную задачу
	if len(path) > len("/tasks/") {
		idStr := strings.TrimPrefix(path, "/tasks/")
		id, err := strconv.Atoi(idStr)
		if err != nil || id < 1 {
			http.Error(w, "Invalid ID", http.StatusBadRequest)
			return
		}

		switch r.Method {
		case http.MethodGet:
			task, err := h.service.GetByID(id)
			if err != nil {
				http.Error(w, "Task not found", http.StatusNotFound)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(task)

		case http.MethodPut:
			var req struct {
				Title       string `json:"title"`
				Description string `json:"description"`
				Done        bool   `json:"done"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				http.Error(w, "Invalid body", http.StatusBadRequest)
				return
			}
			if req.Title == "" {
				http.Error(w, "Title cannot be empty", http.StatusBadRequest)
				return
			}
			task, err := h.service.Update(id, req.Title, req.Description, req.Done)
			if err != nil {
				http.Error(w, "Task not found", http.StatusNotFound)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(task)

		case http.MethodDelete:
			err := h.service.Delete(id)
			if err != nil {
				http.Error(w, "Task not found", http.StatusNotFound)
				return
			}
			w.WriteHeader(http.StatusNoContent)

		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
		return
	}

	// Если путь /tasks (список или создание)
	switch r.Method {
	case http.MethodGet:
		tasks := h.service.GetAll()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(tasks)

	case http.MethodPost:
		var req struct {
			Title       string `json:"title"`
			Description string `json:"description"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid body", http.StatusBadRequest)
			return
		}
		if req.Title == "" {
			http.Error(w, "Title cannot be empty", http.StatusBadRequest)
			return
		}
		task := h.service.Create(req.Title, req.Description)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(task)

	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}
