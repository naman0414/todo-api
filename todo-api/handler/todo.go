package handler

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"

	"todo-api/middleware"
	"todo-api/model"
	"todo-api/repository"
)

type TodoHandler struct {
	repo *repository.TodoRepository
}

func NewTodoHandler(repo *repository.TodoRepository) *TodoHandler {
	return &TodoHandler{repo: repo}
}

func respondJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if payload != nil {
		json.NewEncoder(w).Encode(payload)
	}
}

func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, map[string]string{"error": message})
}

func decodeJSON(r *http.Request, dst any) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		return err
	}
	if decoder.More() {
		return errors.New("body must only contain a single JSON object")
	}
	return nil
}

// GET /todos
// func (h *TodoHandler) GetAll(w http.ResponseWriter, r *http.Request) {
// 	userID, _ := middleware.GetUserID(r.Context())

// 	todos, err := h.repo.GetAll(r.Context(), userID)
// 	if err != nil {
// 		log.Printf("[ERROR] GetAll failed: %v\n", err)
// 		respondError(w, http.StatusInternalServerError, "failed to fetch todos")
// 		return
// 	}
// 	respondJSON(w, http.StatusOK, todos)
// }
// GET /todos
func (h *TodoHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.GetUserID(r.Context())

	// Parse query parameters
	query := r.URL.Query()
	
	page, _ := strconv.Atoi(query.Get("page"))
	if page < 1 {
		page = 1
	}

	limit, _ := strconv.Atoi(query.Get("limit"))
	if limit < 1 || limit > 100 {
		limit = 10 // default page size
	}

	var completed *bool
	if val := query.Get("completed"); val != "" {
		b, err := strconv.ParseBool(val)
		if err == nil {
			completed = &b
		}
	}

	filter := model.TodoFilter{
		Search:    strings.TrimSpace(query.Get("search")),
		Completed: completed,
		Page:      page,
		Limit:     limit,
	}

	resp, err := h.repo.GetAll(r.Context(), userID, filter)
	if err != nil {
		log.Printf("[ERROR] GetAll failed: %v\n", err)
		respondError(w, http.StatusInternalServerError, "failed to fetch todos")
		return
	}

	respondJSON(w, http.StatusOK, resp)
}
// GET /todos/{id}
func (h *TodoHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.GetUserID(r.Context())

	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		respondError(w, http.StatusBadRequest, "invalid todo ID")
		return
	}

	todo, err := h.repo.GetByID(r.Context(), id, userID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			respondError(w, http.StatusNotFound, "todo not found")
			return
		}
		log.Printf("[ERROR] GetByID failed: %v\n", err)
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	respondJSON(w, http.StatusOK, todo)
}

// POST /todos
func (h *TodoHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.GetUserID(r.Context())

	var req model.CreateTodoRequest
	if err := decodeJSON(r, &req); err != nil {
		if errors.Is(err, io.EOF) {
			respondError(w, http.StatusBadRequest, "request body cannot be empty")
			return
		}
		respondError(w, http.StatusBadRequest, "invalid JSON payload: "+err.Error())
		return
	}

	if strings.TrimSpace(req.Title) == "" {
		respondError(w, http.StatusBadRequest, "title is required and cannot be empty")
		return
	}

	todo, err := h.repo.Create(r.Context(), req, userID)
	if err != nil {
		log.Printf("[ERROR] Create Todo failed: %v\n", err)
		respondError(w, http.StatusInternalServerError, "failed to create todo")
		return
	}

	respondJSON(w, http.StatusCreated, todo)
}

// PUT /todos/{id}
func (h *TodoHandler) Update(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.GetUserID(r.Context())

	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		respondError(w, http.StatusBadRequest, "invalid todo ID")
		return
	}

	var req model.UpdateTodoRequest
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid JSON payload: "+err.Error())
		return
	}

	if req.Title != nil && strings.TrimSpace(*req.Title) == "" {
		respondError(w, http.StatusBadRequest, "title cannot be empty")
		return
	}

	todo, err := h.repo.Update(r.Context(), id, userID, req)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			respondError(w, http.StatusNotFound, "todo not found")
			return
		}
		log.Printf("[ERROR] Update Todo failed: %v\n", err)
		respondError(w, http.StatusInternalServerError, "failed to update todo")
		return
	}

	respondJSON(w, http.StatusOK, todo)
}

// DELETE /todos/{id}
func (h *TodoHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.GetUserID(r.Context())

	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		respondError(w, http.StatusBadRequest, "invalid todo ID")
		return
	}

	err = h.repo.Delete(r.Context(), id, userID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			respondError(w, http.StatusNotFound, "todo not found")
			return
		}
		log.Printf("[ERROR] Delete Todo failed: %v\n", err)
		respondError(w, http.StatusInternalServerError, "failed to delete todo")
		return
	}

	respondJSON(w, http.StatusNoContent, nil)
}