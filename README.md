# Golang Events Backend API

A modern, RESTful backend for managing events, users, and attendees, featuring JWT authentication, robust CRUD operations, and Docker deployment.

![Go](https://img.shields.io/badge/Go-1.21%2B-blue)
![License](https://img.shields.io/badge/license-MIT-green)
![Database](https://img.shields.io/badge/Database-SQLite3-informational)

## 🚀 Features

- **JWT Authentication** — Secure user actions with stateless auth.
- **User Registration & Login** — Create accounts and login to get JWT tokens.
- **Event CRUD (Create, Read, Update, Delete)** — Full lifecycle management of events.
- **Attendee CRUD** — Join, manage, and track event attendees.
- **RESTful API** — Intuitive, predictable endpoints.
- **SQLite Storage** — Fast, lightweight, and easy to deploy.
- **Dockerized** — Fully containerized for local dev and easy deployment.


## Project Structure

The project follows a standard Go project layout to separate concerns and improve maintainability.

```
```
.
├── cmd/
│   ├── api/                # Main application entry point and HTTP handlers
│   │   ├── main.go
│   │   ├── auth.go
│   │   ├── events.go
│   │   ├── middleware.go
│   │   ├── routes.go
│   │   └── server.go
│   └── migrate/            # Database migration tool
│       ├── main.go
│       └── migrations/     # SQL migration files
├── docs/                   # Swagger API documentation files
│   ├── docs.go
│   └── swagger.json
├── internal/
│   ├── database/           # Database models and data access logic
│   │   ├── models.go
│   │   ├── users.go
│   │   ├── events.go
│   │   └── attendees.go
│   └── env/                # Environment variable helpers
│       └── env.go
├── Dockerfile              # Container definition for the application
├── docker-compose.yaml     # Docker Compose configuration
├── go.mod                  # Go module dependencies
└── README.md
```
.
```

## Getting Started

Follow these instructions to get a local copy of the project up and running.

### Prerequisites

*   **Go**: Version 1.20 or higher.
*   **migrate CLI**: The tool used to manage database schema changes. Install it with:
    ```sh
    go install -tags 'sqlite3' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
    ```
    Ensure your Go bin directory is in your system's PATH.

### Installation & Setup

1.  **Clone the repository:**
    ```sh
    git clone https://github.com/your-username/go-events.git
    cd go-events
    ```

2.  **Install dependencies:**
    ```sh
    go mod tidy
    ```

3.  **Run database migrations:**
    This will create the necessary tables in the `data.db` SQLite database.
    ```sh
    go run ./cmd/migrate/main.go up
    ```

4.  **Generate Swagger documentation:**
    ```sh
    swag init --dir cmd/api --parseDependency --parseInternal --parseDepth 1
    ```

5.  **Run the server:**
    ```sh
    go run ./cmd/api/main.go
    ```

6.  **Access the API:**
    *   The server will be running at `http://localhost:8080`.
    *   API documentation is available at `http://localhost:8080/swagger/index.html`.