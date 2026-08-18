package repository

import (
	"context"
	"errors"
	"fmt"
	"time"
	"math"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"todo-api/model"
)

var ErrNotFound = errors.New("record not found")

type TodoRepository struct {
	pool *pgxpool.Pool
}

func NewTodoRepository(pool *pgxpool.Pool) *TodoRepository {
	return &TodoRepository{pool: pool}
}

// // GetAll returns all todos belonging to the authenticated user
// func (r *TodoRepository) GetAll(ctx context.Context, userID int64) ([]model.Todo, error) {
// 	query := `
// 		SELECT id, user_id, title, description, completed, created_at, updated_at
// 		FROM todos
// 		WHERE user_id = $1
// 		ORDER BY id ASC;
// 	`
// 	rows, err := r.pool.Query(ctx, query, userID)
// 	if err != nil {
// 		return nil, fmt.Errorf("failed to query todos: %w", err)
// 	}
// 	defer rows.Close()

// 	todos := make([]model.Todo, 0)
// 	for rows.Next() {
// 		var t model.Todo
// 		if err := rows.Scan(&t.ID, &t.UserID, &t.Title, &t.Description, &t.Completed, &t.CreatedAt, &t.UpdatedAt); err != nil {
// 			return nil, fmt.Errorf("failed to scan row: %w", err)
// 		}
// 		todos = append(todos, t)
// 	}

// 	return todos, rows.Err()
// }

// GetAll fetches paginated and filtered todos for a specific user
func (r *TodoRepository) GetAll(ctx context.Context, userID int64, filter model.TodoFilter) (*model.PaginatedResponse, error) {
	// Base query condition
	whereClauses := []string{"user_id = $1"}
	args := []any{userID}
	argIdx := 2

	// Optional completed status filter
	if filter.Completed != nil {
		whereClauses = append(whereClauses, fmt.Sprintf("completed = $%d", argIdx))
		args = append(args, *filter.Completed)
		argIdx++
	}

	// Optional text search in title or description (ILIKE for case-insensitive match)
	if filter.Search != "" {
		whereClauses = append(whereClauses, fmt.Sprintf("(title ILIKE $%d OR description ILIKE $%d)", argIdx, argIdx))
		args = append(args, "%"+filter.Search+"%")
		argIdx++
	}

	whereSQL := strings.Join(whereClauses, " AND ")

	// 1. Get total count matching the filters
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM todos WHERE %s;", whereSQL)
	var totalCount int64
	if err := r.pool.QueryRow(ctx, countQuery, args...).Scan(&totalCount); err != nil {
		return nil, fmt.Errorf("failed to get total count: %w", err)
	}

	// Calculate pagination offsets
	if filter.Limit <= 0 {
		filter.Limit = 10
	}
	if filter.Page <= 0 {
		filter.Page = 1
	}
	offset := (filter.Page - 1) * filter.Limit

	// 2. Fetch the paginated records
	dataQuery := fmt.Sprintf(`
		SELECT id, user_id, title, description, completed, created_at, updated_at
		FROM todos
		WHERE %s
		ORDER BY id DESC
		LIMIT $%d OFFSET $%d;
	`, whereSQL, argIdx, argIdx+1)

	args = append(args, filter.Limit, offset)

	rows, err := r.pool.Query(ctx, dataQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query paginated todos: %w", err)
	}
	defer rows.Close()

	todos := make([]model.Todo, 0)
	for rows.Next() {
		var t model.Todo
		if err := rows.Scan(&t.ID, &t.UserID, &t.Title, &t.Description, &t.Completed, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}
		todos = append(todos, t)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	totalPages := int(math.Ceil(float64(totalCount) / float64(filter.Limit)))
	if totalPages == 0 {
		totalPages = 1
	}

	return &model.PaginatedResponse{
		Data:       todos,
		Page:       filter.Page,
		Limit:      filter.Limit,
		TotalCount: totalCount,
		TotalPages: totalPages,
	}, nil
}
// GetByID returns a specific todo only if owned by the user
func (r *TodoRepository) GetByID(ctx context.Context, id, userID int64) (*model.Todo, error) {
	query := `
		SELECT id, user_id, title, description, completed, created_at, updated_at
		FROM todos
		WHERE id = $1 AND user_id = $2;
	`
	var t model.Todo
	err := r.pool.QueryRow(ctx, query, id, userID).Scan(
		&t.ID, &t.UserID, &t.Title, &t.Description, &t.Completed, &t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to get todo: %w", err)
	}
	return &t, nil
}

// Create inserts a new todo tied to the user
func (r *TodoRepository) Create(ctx context.Context, req model.CreateTodoRequest, userID int64) (*model.Todo, error) {
	query := `
		INSERT INTO todos (user_id, title, description)
		VALUES ($1, $2, $3)
		RETURNING id, user_id, title, description, completed, created_at, updated_at;
	`
	var t model.Todo
	err := r.pool.QueryRow(ctx, query, userID, req.Title, req.Description).Scan(
		&t.ID, &t.UserID, &t.Title, &t.Description, &t.Completed, &t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to insert todo: %w", err)
	}
	return &t, nil
}

// Update updates fields on a todo owned by the user
func (r *TodoRepository) Update(ctx context.Context, id, userID int64, req model.UpdateTodoRequest) (*model.Todo, error) {
	current, err := r.GetByID(ctx, id, userID)
	if err != nil {
		return nil, err
	}

	if req.Title != nil {
		current.Title = *req.Title
	}
	if req.Description != nil {
		current.Description = *req.Description
	}
	if req.Completed != nil {
		current.Completed = *req.Completed
	}
	current.UpdatedAt = time.Now()

	query := `
		UPDATE todos
		SET title = $1, description = $2, completed = $3, updated_at = $4
		WHERE id = $5 AND user_id = $6
		RETURNING id, user_id, title, description, completed, created_at, updated_at;
	`
	var updated model.Todo
	err = r.pool.QueryRow(ctx, query, current.Title, current.Description, current.Completed, current.UpdatedAt, id, userID).Scan(
		&updated.ID, &updated.UserID, &updated.Title, &updated.Description, &updated.Completed, &updated.CreatedAt, &updated.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to update todo: %w", err)
	}
	return &updated, nil
}

// Delete removes a todo owned by the user
func (r *TodoRepository) Delete(ctx context.Context, id, userID int64) error {
	query := `DELETE FROM todos WHERE id = $1 AND user_id = $2;`
	cmd, err := r.pool.Exec(ctx, query, id, userID)
	if err != nil {
		return fmt.Errorf("failed to delete todo: %w", err)
	}
	if cmd.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}