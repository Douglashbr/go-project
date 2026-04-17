# go-base

A Go API built with Fiber, GORM, PostgreSQL, JWT authentication, request validation, and RBAC (role-based access control).

## Requirements

- Go 1.26.2 or newer
- PostgreSQL
- A `.env` file with the database credentials

Example `.env` values used by the project:

```bash
DB_HOST=localhost
DB_NAME=library
DB_PORT=5432
DB_PASSWORD=123456
DB_USER=root
```

## Download

Clone the repository:

```bash
git clone <repository-url>
cd go-base
```

## Install dependencies

Download the Go modules:

```bash
go mod download
```

If you want to refresh the module file too, you can run:

```bash
go mod tidy
```

## Start the project

Run the application directly:

```bash
go run .
```

Or build the binary and run it:

```bash
go build -o ./tmp/main .
./tmp/main
```

The server starts on `0.0.0.0:3000`.

### Development with live reload

The repository includes an Air configuration file, so you can use Air for live reload during development:

```bash
go install github.com/cosmtrek/air@latest
air
```

## Architecture

The project follows a layered structure:

- `main.go` initializes the app, loads environment variables, configures session and CORS middleware, connects to the database, runs migrations, and registers routes.
- `app/adapter` contains integrations and helpers for external concerns such as JWT token creation and validation.
- `app/handler` contains HTTP handlers that receive requests and return responses.
- `app/middleware` contains request middleware for authentication/authorization (RBAC) and validation.
- `app/model` contains domain models and DTOs used by the application.
- `app/repository` contains database access logic using GORM.
- `app/service` contains business rules and application logic.
- `app/routing` wires handlers, middleware, and dependencies into API routes.
- `app/helper` contains shared helper functions such as standardized error responses.
- `app/error` currently mirrors helper error response behavior.
- `database` contains database connection setup and migration execution.
- `tmp` is used as the build output directory for generated binaries.

## Request flow

A typical request goes through these layers:

1. Route registration in `app/routing`
2. Middleware in `app/middleware` when needed
3. Handler in `app/handler`
4. Business logic in `app/service`
5. Data access in `app/repository`
6. PostgreSQL through `database`

## API summary

Current routes are registered under `/api/user`:

- `POST /api/user/signin` - authenticate a user and return a token
- `GET /api/user/` - list users, requires `USER` or `ADMIN` role
- `POST /api/user/` - create a user, requires `ADMIN` role
- `PUT /api/user/` - update a user, requires `ADMIN` role

## RBAC

Authorization is handled with JWT + roles (`ADMIN`, `USER`) through `AuthenticateUser(roles ...string)` middleware. Routes define which roles are allowed.

## Request payloads

### Create user (`POST /api/user/`)

```json
{
  "name": "John",
  "lastName": "Doe",
  "email": "john@example.com",
  "password": "strongpass",
  "role": "USER"
}
```

### Sign in (`POST /api/user/signin`)

```json
{
  "email": "john@example.com",
  "password": "strongpass"
}
```

### Update user (`PUT /api/user/`)

```json
{
  "id": "user-uuid",
  "name": "John",
  "lastName": "Updated",
  "email": "john.updated@example.com",
  "role": "ADMIN"
}
```
