# Todo App (Go + MongoDB + React)

Minimal todo API in Go with a MongoDB backend and a lightweight React frontend (served separately). Users can be created, todos can be created/listed/updated, and the frontend consumes the API.

## Prerequisites
- Go installed (adjust `go.mod` to a real Go version, e.g. `1.22`)
- MongoDB running locally and accessible via `MONGO_URI` in `todo/.env`
- Node/npm only if you want an alternate dev server for the frontend (not required when opening the static HTML)

## Backend
Location: `todo/`

Key files:
- `main.go` – HTTP server, routes, CORS wrapper
- `dbutils/dbConnect.go` – Mongo connection helper
- `dbutils/dboperation.go` – CRUD for users and todos
- `models/` – `User` and `Todo` schemas
- `helper/encrypt.go` – password hashing

### Run the API
```bash
cd todo
go run .
```
Defaults:
- Listens on `:8080`
- Uses DB `todo` and collections `users` and `todos`

### API endpoints
- `GET /health` – simple health check
- `POST /users` – create a user
  - Body: `{ "userName": "alice", "password": "secret123" }`
- `POST /todos` – create a todo
  - Body: `{ "task": "do something", "userId": "<ObjectID>" }`
- `GET /todos?userId=<ObjectID>` – list todos for a user
- `PATCH /todos` – update a todo (basic handler)
  - Body: `{ "todoId": "<ObjectID>", "task": "new text", "done": true }`

### CORS
`main.go` includes a simple CORS middleware. By default it allows `http://localhost:3000`. Adjust `Access-Control-Allow-Origin` as needed or serve the frontend from the same origin to avoid CORS entirely.

## Frontend
Location: `todo/frontend/index.html`

Features:
- Step 0: “Login / Select User” by pasting an existing `userId`
- Step 1: Create user
- Step 2: Add todo for selected user
- Step 3: List todos for selected user

### Run the frontend
Serve the static file (avoid `file://` to bypass CORS issues):
```bash
cd todo/frontend
python -m http.server 3000
# or: npx serve .
```
Then open http://localhost:3000 (or whatever port you served on). Ensure the API is reachable at http://localhost:8080 or update `API_BASE` in `index.html`.

## Notes / Future work
- Reuse a single Mongo client instead of connecting twice.
- Add `UpdatedAt` to todos and update that field (currently reuses `CreatedAt`).
- Implement DELETE endpoints and better error responses.
- Add input validation on the backend and sanitize responses.
- Add tests for the db operations and handlers.
