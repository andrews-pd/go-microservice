
# Go Microservice

This project is a microservice written in Go.

## Structure
- `main.go`: Main service file.
- `go.mod` and `go.sum`: Dependency management.
- `tasks.db`: Local database (probably SQLite).
- `test.http`: File for HTTP endpoint tests.

## How to run

```bash
go run main.go
```

## Requirements
- Go 1.18 or higher

## Tests
Use the `test.http` file to test the microservice's HTTP endpoints.
