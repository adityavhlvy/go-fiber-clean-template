# 🚀 Go Fiber Clean Architecture Template

![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![Fiber](https://img.shields.io/badge/Fiber-v3-000000?style=for-the-badge&logo=gofiber&logoColor=white)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-16-316192?style=for-the-badge&logo=postgresql&logoColor=white)
![Docker](https://img.shields.io/badge/Docker-Enabled-2496ED?style=for-the-badge&logo=docker&logoColor=white)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

A production-ready, standardized, and robust Go Fiber template implementing **Clean Architecture**. Designed for scalability, maintainability, and developer happiness.

---

## ✨ Features

-   **🏗 Clean Architecture**: Strict separation of concerns (Entities, Usecase, Repository, Delivery).
-   **⚡️ Go Fiber v3**: High-performance web framework.
-   **🐘 PostgreSQL & dbr**: Robust database with a fast and safe SQL builder.
-   **🔄 Auto Migrations**: Embedded SQL migrations using `goose` run automatically on startup.
-   **📝 Structured Logging**: Zerolog implementation compatible with Elasticsearch/Datadog.
-   **🛡 Standardized Responses**: Uniform JSON response format (`WebResponse`) for all endpoints.
-   **🗑 Soft & Hard Delete**: Built-in support for Soft Kill (with Restore) and Hard Kill.
-   **⏱ Database Triggers**: Automatic handling of `updated_at` timestamps via PostgreSQL triggers.
-   **🛑 Graceful Shutdown**: Handles OS signals to ensure safe shutdown of connections.
-   **🐳 Docker Ready**: Includes `docker-compose` for instant database setup.

---

## 🛠 Tech Stack

| Category | Technology | Description |
| :--- | :--- | :--- |
| **Language** | Go (Golang) | The core language. |
| **Framework** | Fiber v3 | Express-inspired web framework. |
| **Database** | PostgreSQL 16 | Relational database. |
| **ORM/Builder** | dbr | Fast and flexible SQL builder. |
| **Migration** | Goose | Database migration tool (Embedded). |
| **Logging** | Zerolog | Zero allocation JSON logger. |
| **Config** | Viper | Configuration management. |

---

## 🚀 Getting Started

### Prerequisites

-   Go 1.21+
-   Docker & Docker Compose

### Installation

1.  **Clone the repository**
    ```bash
    git clone https://github.com/yourusername/go-fiber-clean-template.git
    cd go-fiber-clean-template
    ```

2.  **Setup Environment**
    Copy the example environment file:
    ```bash
    cp .env.example .env
    ```
    *Adjust `.env` variables if needed.*

3.  **Start Database**
    ```bash
    docker-compose up -d
    ```

4.  **Run Application**
    ```bash
    go run cmd/web/main.go
    ```
    *Migrations will run automatically!*

---

## 📡 API Endpoints

All responses follow the standard JSON format:
```json
{
    "code": 200,
    "status": "OK",
    "message": "Success message",
    "data": { ... }
}
```

### Users

| Method | Endpoint | Description |
| :--- | :--- | :--- |
| `POST` | `/api/v1/users` | Create a new user. |
| `GET` | `/api/v1/users` | Get all users (pagination supported). |
| `GET` | `/api/v1/users/:id` | Get a user by ID. |
| `PATCH` | `/api/v1/users/:id` | Update a user (Partial). |
| `DELETE` | `/api/v1/users/:id` | **Soft Kill** a user. |
| `DELETE` | `/api/v1/users/:id/hard` | **Hard Kill** a user (Permanent). |
| `PATCH` | `/api/v1/users/:id/restore` | **Restore** a soft-deleted user. |

---

## 📂 Project Structure

```
.
├── cmd
│   └── web
│       └── main.go          # Application Entry Point
├── internal
│   ├── config               # Configuration & Database Connection
│   │   └── database
│   │       └── migration    # SQL Migration Files
│   ├── delivery             # HTTP Layer (Handlers, Routes, Middleware)
│   ├── entity               # Domain Entities
│   ├── model                # Data Transfer Objects (DTOs)
│   ├── repository           # Database Access Layer
│   ├── usecase              # Business Logic Layer
│   └── utils                # Utilities (Logger, etc.)
├── logs                     # Application Logs
├── .env                     # Environment Variables
├── docker-compose.yml       # Docker Services
└── go.mod                   # Go Dependencies
```

---

## 🧩 Architecture Overview

```mermaid
graph TD
    subgraph ClientSide["Client Side"]
        Client["User / Client"]
    end

    subgraph App["Go Fiber Application"]
        direction TB
        Delivery["Delivery Layer
        (HTTP Handlers and Routes)"]
        Usecase["Usecase Layer
        (Business Logic)"]
        Repository["Repository Layer
        (Data Access)"]

        Delivery -->|Parse Request / DTO| Usecase
        Usecase -->|Domain Entities| Repository
    end

    subgraph Infrastructure["Infrastructure"]
        Database["PostgreSQL
        Database"]
    end

    Client -->|HTTP / JSON| Delivery
    Repository -->|SQL Query| Database
    Database -->|Result Rows| Repository
    Repository -->|Entities| Usecase
    Usecase -->|Response Model| Delivery
    Delivery -->|JSON Response| Client

    style Client fill:#f9f,stroke:#333,stroke-width:2px
    style Delivery fill:#bbf,stroke:#333,stroke-width:2px
    style Usecase fill:#bfb,stroke:#333,stroke-width:2px
    style Repository fill:#fbf,stroke:#333,stroke-width:2px
    style Database fill:#ff9,stroke:#333,stroke-width:2px
```

---

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

1.  Fork the Project
2.  Create your Feature Branch (`git checkout -b feature/AmazingFeature`)
3.  Commit your Changes (`git commit -m 'Add some AmazingFeature'`)
4.  Push to the Branch (`git push origin feature/AmazingFeature`)
5.  Open a Pull Request

---

Made with ❤️ by **KuraNinja**
