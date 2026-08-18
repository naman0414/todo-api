package model

import "time"

type Todo struct {
	ID          int64     `json:"id"`
	UserID      int64     `json:"user_id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Completed   bool      `json:"completed"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CreateTodoRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

type UpdateTodoRequest struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
	Completed   *bool   `json:"completed"`
}

// TodoFilter holds query parameters for filtering and pagination
type TodoFilter struct {
	Search    string
	Completed *bool
	Page      int
	Limit     int
}

// PaginatedResponse wraps list results with pagination metadata
type PaginatedResponse struct {
	Data       []Todo `json:"data"`
	Page       int    `json:"page"`
	Limit      int    `json:"limit"`
	TotalCount int64  `json:"total_count"`
	TotalPages int    `json:"total_pages"`
}