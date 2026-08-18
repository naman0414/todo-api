# Multi-Tenant Go Todo API

A high-performance, stateless RESTful API built in Go (standard library) and PostgreSQL, featuring JWT authentication, role-based data isolation, dynamic query filtering, schema migrations, and Docker containerization.

## Architecture & Features

- **Standard Library Routing**: Implemented using Go 1.22+ `http.ServeMux` (no third-party web frameworks).
- **Multi-Tenancy**: Strict data isolation per user (`user_id` context propagation).
- **Authentication**: Stateless JWT auth (`golang-jwt/v5`) and salted password hashing (`bcrypt`).
- **Data Persistence**: Raw parameterized SQL queries with `pgx/v5` connection pooling.
- **Automated Schema Migrations**: Embedded SQL migrations executed on startup via `golang-migrate` and `io/fs`.
- **Dynamic Querying**: Raw SQL search (`ILIKE`), boolean status filtering, and offset-based pagination.
- **Resilience**: Panic recovery middleware, structured request logging, and graceful server shutdowns.
- **Containerization**: Multi-stage `Dockerfile` producing a minimal ~15MB Alpine runtime image.

## Tech Stack

- **Language**: Go 1.22+
- **Database**: PostgreSQL 16
- **Driver**: `jackc/pgx/v5`
- **Containerization**: Docker & Docker Compose

## Getting Started

### Prerequisites
- [Docker Desktop](https://www.docker.com/products/docker-desktop/) installed and running.

### Running with Docker Compose
```bash
# Clone the repository
git clone [https://github.com/YOUR_USERNAME/todo-api.git](https://github.com/YOUR_USERNAME/todo-api.git)
cd todo-api

# Start PostgreSQL and API containers
docker compose up --build -d