# SweChallenge Project

## Tech Stack

- **Backend:** Go (Golang)
- **API:** RESTful, documented with Swagger
- **Frontend:** Vue.js with TailwindCSS and shadcn-vue
- **Dependency Management:** pnpm
- **Containerization:** Docker/Docker Compose
- **Live Reload in Dev:** [air](https://github.com/cosmtrek/air)

## Functionality

- **API Endpoints:**  
  - Health check (`/ping`)
  - Fetch stocks (`/api/stocks?page=MLSS`)
  - External API integration (example: `https://api.karenai.click/swechallenge/list`)

- **API Documentation:**  
  Generate Swagger docs for all Go API routes with:
  ```
  make swagger
  ```

- **Development Environment:**  
  - Start development with live reload:
    ```
    make develop
    ```
  - Uses Docker Compose (`docker-compose.dev.yaml`) for local development.

## API Examples

Example request for health check:
```http
GET http://localhost:8080/ping
```

Get stocks data:
```http
GET http://localhost:8080/api/stocks?page=MLSS
Content-Type: application/json
```


## Getting Started

1. Start development environment:
    ```
    make develop
    ```

2. Generate/update Swagger docs:
    ```
    make swagger
    ```

3. Run using Docker Compose:
    ```
    docker-compose -f docker-compose.dev.yaml up
    ```

---

