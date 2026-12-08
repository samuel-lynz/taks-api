# Go Task API

A small REST API for creating, reading, updating, and deleting tasks. The current application uses Go's `net/http` package and MongoDB.

## The Important Entry Point

Run the current folder-based application with:

```bash
go test ./...
go run ./cmd/server
```

Do not use `go run .` for the current application. That command runs the older root-level implementation in `main.go`. The maintained application starts at `cmd/server/main.go`.

When the server starts successfully, it listens on the port configured by `PORT`, normally:

```text
http://localhost:8080
```

## Project Structure

```text
go-task-api/
├── cmd/server/main.go                 Application entry point
├── internal/
│   ├── config/config.go                Environment configuration
│   ├── database/mongo.go               MongoDB connection
│   ├── handlers/task_handler.go        HTTP request and response logic
│   ├── middleware/logger.go            Request logging middleware
│   ├── models/task.go                  Task data structure
│   ├── repository/task_repository.go  MongoDB persistence logic
│   ├── routes/routes.go                URL and HTTP method registration
│   └── services/task_service.go        Application/service layer
├── migrations/001_create_tasks.js     Optional MongoDB setup script
├── .env                               Local configuration, not committed
├── .gitignore                         Files Git should ignore
├── go.mod                             Module name and dependencies
├── go.sum                             Dependency checksums
├── main.go                            Legacy root entry point
├── RestAPI.go                         Legacy root HTTP handlers
├── task.go                             Legacy root model and Mongo store
├── connectionString.go                 Legacy root Mongo connection helper
├── StrucAndFuction.go                  Legacy commented learning examples
└── handlers                            Legacy placeholder file
```

## How the Application Starts

The startup flow is:

```text
cmd/server/main.go
        |
        v
config.Load() -------------------- reads .env, PORT, MONGODB_URI, MONGODB_DB
        |
        v
database.Connect() --------------- creates Mongo client and pings MongoDB
        |
        v
repository.NewMongoTaskStore() --- selects the taskdb.tasks collection
        |
        v
services.NewTaskService() -------- receives the repository
        |
        v
handlers.NewTaskHandler() ------- receives the service
        |
        v
routes.Register() ---------------- connects URLs to handler methods
        |
        v
middleware.Logger(mux) ----------- logs each request
        |
        v
http.ListenAndServe() ------------ starts the HTTP server
```

The important idea is dependency direction:

```text
HTTP request -> route -> handler -> service -> repository -> MongoDB
HTTP response <- route <- handler <- service <- repository <- MongoDB
```

Each layer has one main responsibility. The handler should not contain MongoDB queries, and the repository should not know about HTTP status codes.

## Folder and File Responsibilities

### `cmd/server/main.go`

This is the executable entry point for the new application. It creates the objects that the other packages need and connects them together:

1. Load configuration.
2. Connect to MongoDB.
3. Create the repository.
4. Create the service using the repository.
5. Create the handler using the service.
6. Register routes.
7. Add logging middleware.
8. Start the HTTP server.

This file is intentionally mostly wiring. Business rules belong in lower layers.

### `internal/config/config.go`

Defines the `Config` structure and `Load` function. It loads `.env` with `godotenv`, then reads:

- `PORT`: HTTP port, default `8080`.
- `MONGODB_URI`: MongoDB connection string, default `mongodb://localhost:27017`.
- `MONGODB_DB`: database name, default `taskdb`.

Go does not automatically load `.env`; `godotenv.Load()` is what makes those values available.

### `internal/database/mongo.go`

Defines `database.Connect`. It creates a MongoDB client, pings the primary server with a five-second timeout, and returns an error if MongoDB cannot be reached. The application stops during startup when this connection fails because the API cannot work without its database.

### `internal/models/task.go`

Defines the shared `models.Task` type. The BSON tags describe MongoDB fields and the JSON tags describe API fields:

- `ID`: MongoDB `ObjectID`, returned as `id` in JSON.
- `Title`: required conceptually by the API, though validation is not yet implemented.
- `Description`: optional text.
- `Completed`: completion state.
- `CreatedAt` and `UpdatedAt`: timestamps.

The same model crosses the service and repository boundary. This keeps the data shape consistent.

### `internal/repository/task_repository.go`

The package contains:

- `TaskRepository`: an interface describing storage operations.
- `MongoTaskStore`: the MongoDB implementation of that interface.
- `Create`, `GetByID`, `GetAll`, `Update`, and `Delete`: MongoDB operations.

This is the persistence layer. It knows MongoDB details such as collections, BSON filters, `InsertOne`, and `UpdateOne`, but it does not know HTTP routes.

### `internal/services/task_service.go`

`TaskService` receives a `TaskRepository` interface and forwards task operations to it. Although the current service logic is intentionally thin, this layer is where application rules should go later, such as:

- validating that a title is not empty;
- preventing invalid state transitions;
- enforcing permissions;
- coordinating multiple repositories.

Using the repository interface means the service can be tested with a fake repository instead of a real MongoDB server.

### `internal/handlers/task_handler.go`

Defines the HTTP-facing `TaskHandler`. It:

- reads path parameters such as `{id}`;
- decodes JSON request bodies;
- calls the service;
- converts errors into HTTP responses;
- encodes task results as JSON.

The `TaskService` interface is declared here so the handler depends on behavior, not on a concrete service type. This is useful for unit testing.

### `internal/routes/routes.go`

The `Register` function maps HTTP methods and paths to handler methods:

```text
GET    /api/tasks       -> List
GET    /api/tasks/{id}  -> Get
POST   /api/tasks       -> Create
PUT    /api/tasks/{id}  -> Update
DELETE /api/tasks/{id}  -> Delete
```

Go 1.22 or newer is needed for the method-and-path patterns used by `http.ServeMux`.

### `internal/middleware/logger.go`

Wraps the router and logs the method, URL path, and request duration after each request. Middleware receives an `http.Handler` and returns another `http.Handler`.

### `migrations/001_create_tasks.js`

An optional MongoDB shell script. It creates the `tasks` collection and an index on `createdAt`:

```bash
mongosh taskdb migrations/001_create_tasks.js
```

MongoDB can also create the collection automatically on the first insert, so this script is not required for the Go server to start.

### `go.mod` and `go.sum`

`go.mod` identifies the module and lists dependencies. The important dependencies are:

- MongoDB Go Driver v2 for database access.
- `github.com/joho/godotenv` for loading `.env`.

`go.sum` stores checksums so Go can verify downloaded dependencies. Do not edit it manually; use commands such as `go mod tidy` when dependencies change.

### `.env` and `.gitignore`

`.env` supplies local configuration. It should remain uncommitted because MongoDB credentials are secrets. `.gitignore` excludes it from Git.

Use a safe example file for sharing configuration:

```env
PORT=8080
MONGODB_URI=mongodb://localhost:27017
MONGODB_DB=taskdb
```

Never publish a real database password. If credentials have been exposed, rotate them in MongoDB Atlas.

## API Examples

List all tasks:

```bash
curl http://localhost:8080/api/tasks
```

Create a task:

```bash
curl -X POST http://localhost:8080/api/tasks \
  -H 'Content-Type: application/json' \
  -d '{"title":"Learn Go","description":"Understand package flow"}'
```

Get one task:

```bash
curl http://localhost:8080/api/tasks/TASK_ID
```

Update a task:

```bash
curl -X PUT http://localhost:8080/api/tasks/TASK_ID \
  -H 'Content-Type: application/json' \
  -d '{"title":"Learn Go deeply","completed":true}'
```

Delete a task:

```bash
curl -X DELETE http://localhost:8080/api/tasks/TASK_ID
```

## How to Learn the Flow

Read the project in this order:

1. Start with `cmd/server/main.go`. Ignore the implementation details and identify the objects being created.
2. Open `routes.Register` and match each URL to a handler method.
3. Read one handler end to end, preferably `Create`: decode JSON, call service, choose status code, encode JSON.
4. Follow that service call into `TaskService.Create`.
5. Follow the service call into `MongoTaskStore.Create`.
6. Compare the Go `models.Task` fields with the JSON request and MongoDB document.
7. Read `database.Connect` to understand why startup depends on MongoDB.
8. Add tests using a fake `TaskService` or fake `TaskRepository` so you can study each layer without a live database.

A useful tracing exercise is to add a task and write down the function order:

```text
main
  -> routes.Register
  -> TaskHandler.Create
  -> TaskService.Create
  -> MongoTaskStore.Create
  -> MongoDB
```

Then trace the response in reverse. This is the central flow of the entire project.

## Common Problems

### `connection refused` on `localhost:27017`

No local MongoDB server is running. Either start MongoDB or set `MONGODB_URI` to a reachable MongoDB Atlas connection string.

### Atlas hostname cannot be resolved

Check the exact connection string in MongoDB Atlas, DNS/network access, and the Atlas IP access list. A malformed or outdated `mongodb+srv` hostname cannot connect even when the Go code is correct.

### `address already in use`

Another process is using the configured port. Stop it or choose another port:

```bash
PORT=8081 go run ./cmd/server
```

### `go run .` behaves differently

The root package contains an earlier implementation. Use `go run ./cmd/server` for the layered application documented here.

### A request returns `400` or `404`

Check that the JSON is valid, the HTTP method is correct, and the ID is a valid MongoDB ObjectID hexadecimal string.

## Useful Commands

```bash
gofmt -w cmd internal
go test ./...
go vet ./...
go mod tidy
go run ./cmd/server
```

The most important success check is:

```text
go test ./...        # every package builds
go run ./cmd/server  # server reaches "listening on :8080"
```
