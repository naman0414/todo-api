package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"todo-api/db"
	"todo-api/handler"
	"todo-api/middleware"
	"todo-api/repository"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	connStr := os.Getenv("DATABASE_URL")
	if connStr == "" {
		connStr = "postgres://postgres:secretpassword@localhost:5432/postgres?sslmode=disable"
	}

	ctx := context.Background()
	pool, err := db.ConnectDB(ctx, connStr)
	if err != nil {
		log.Fatalf("Database connection error: %v", err)
	}
	defer func() {
		log.Println("Closing database pool...")
		pool.Close()
	}()

	if err := db.RunMigrations(connStr); err != nil {
	log.Fatalf("Migration error: %v", err)
	}

	// Repositories
	todoRepo := repository.NewTodoRepository(pool)
	userRepo := repository.NewUserRepository(pool)

	// Handlers
	todoHandler := handler.NewTodoHandler(todoRepo)
	userHandler := handler.NewUserHandler(userRepo)

	mux := http.NewServeMux()

	// Public Auth Endpoints
	mux.HandleFunc("POST /register", userHandler.Register)
	mux.HandleFunc("POST /login", userHandler.Login)
	// Liveness / Readiness check endpoint
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
    // Verify DB connectivity
    if err := pool.Ping(r.Context()); err != nil {
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusServiceUnavailable)
        w.Write([]byte(`{"status":"unhealthy","database":"disconnected"}`))
        return
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)
    w.Write([]byte(`{"status":"healthy","database":"connected"}`))
	})

	// Protected Todo Endpoints (wrapped with RequireAuth)
	mux.Handle("GET /todos", middleware.RequireAuth(http.HandlerFunc(todoHandler.GetAll)))
	mux.Handle("GET /todos/{id}", middleware.RequireAuth(http.HandlerFunc(todoHandler.GetByID)))
	mux.Handle("POST /todos", middleware.RequireAuth(http.HandlerFunc(todoHandler.Create)))
	mux.Handle("PUT /todos/{id}", middleware.RequireAuth(http.HandlerFunc(todoHandler.Update)))
	mux.Handle("DELETE /todos/{id}", middleware.RequireAuth(http.HandlerFunc(todoHandler.Delete)))

	// Global Middleware Pipeline
	var handlerStack http.Handler = mux
	handlerStack = middleware.Logger(handlerStack)
	handlerStack = middleware.Recoverer(handlerStack)
	handlerStack = middleware.CORS(handlerStack)

	server := &http.Server{
		Addr:         ":" + port,
		Handler:      handlerStack,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	go func() {
		log.Printf("Server listening on port %s...\n", port)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("HTTP server error: %v", err)
		}
	}()

	shutdownChan := make(chan os.Signal, 1)
	signal.Notify(shutdownChan, os.Interrupt, syscall.SIGTERM)

	sig := <-shutdownChan
	log.Printf("Received signal: %v. Initiating graceful shutdown...\n", sig)

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Graceful shutdown failed: %v", err)
	}

	log.Println("Server stopped cleanly.")
}