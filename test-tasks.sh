#!/bin/sh
# Sends fake tasks to a running clod-coder instance for testing.
# Tasks arrive every 2s via TCP. The connection stays open until the game
# completes the task (closes it), then the next one is sent.

ADDR="${CLOD_CODER_ADDR:-127.0.0.1:31337}"

send_task() {
    tool="$1"
    file="$2"
    content="$3"
    escaped=$(printf '%s' "$content" | sed 's/\\/\\\\/g; s/"/\\"/g; s/\t/\\t/g' | awk '{printf "%s\\n", $0}' | sed '$ s/\\n$//')
    json="{\"type\":\"pre_tool_use\",\"tool\":\"$tool\",\"content\":\"$escaped\",\"metadata\":{\"file_path\":\"$file\"}}"
    printf '%s\n' "$json" | nc -q -1 "$ADDR" 2>/dev/null || printf '%s\n' "$json" | nc -w 300 "$ADDR"
}

echo "Sending test tasks to $ADDR..."
echo "Start clod-coder in another terminal if it isn't running."
echo ""

send_task "Write" "src/auth/middleware.go" 'package auth

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type contextKey string

const userIDKey contextKey = "user_id"

func AuthMiddleware(secret []byte) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			if !strings.HasPrefix(header, "Bearer ") {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}

			tokenStr := strings.TrimPrefix(header, "Bearer ")
			token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
				return secret, nil
			})
			if err != nil || !token.Valid {
				http.Error(w, "invalid token", http.StatusForbidden)
				return
			}

			claims := token.Claims.(jwt.MapClaims)
			ctx := context.WithValue(r.Context(), userIDKey, claims["sub"])
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}'
echo "  [1/5] Write middleware.go - done"
sleep 2

send_task "Bash" "" 'go test -v ./internal/auth/...
=== RUN   TestAuthMiddleware
=== RUN   TestAuthMiddleware/valid_token
=== RUN   TestAuthMiddleware/expired_token
=== RUN   TestAuthMiddleware/missing_header
--- PASS: TestAuthMiddleware (0.02s)
    --- PASS: TestAuthMiddleware/valid_token (0.01s)
    --- PASS: TestAuthMiddleware/expired_token (0.00s)
    --- PASS: TestAuthMiddleware/missing_header (0.00s)
PASS
ok  	github.com/example/app/internal/auth	0.034s'
echo "  [2/5] Bash test run - done"
sleep 2

send_task "Edit" "internal/db/queries.go" 'func (q *Queries) GetUserByEmail(ctx context.Context, email string) (*User, error) {
	row := q.db.QueryRowContext(ctx,
		`SELECT id, email, name, created_at, updated_at
		 FROM users
		 WHERE email = $1 AND deleted_at IS NULL`,
		email,
	)

	var u User
	err := row.Scan(&u.ID, &u.Email, &u.Name, &u.CreatedAt, &u.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get user by email: %w", err)
	}
	return &u, nil
}'
echo "  [3/5] Edit queries.go - done"
sleep 2

send_task "Write" "deploy/docker-compose.yml" 'version: "3.8"

services:
  app:
    build:
      context: .
      dockerfile: Dockerfile
    ports:
      - "8080:8080"
    environment:
      - DATABASE_URL=postgres://app:secret@db:5432/appdb?sslmode=disable
      - JWT_SECRET=${JWT_SECRET}
      - LOG_LEVEL=info
    depends_on:
      db:
        condition: service_healthy
    restart: unless-stopped

  db:
    image: postgres:16-alpine
    volumes:
      - pgdata:/var/lib/postgresql/data
      - ./migrations:/docker-entrypoint-initdb.d
    environment:
      - POSTGRES_USER=app
      - POSTGRES_PASSWORD=secret
      - POSTGRES_DB=appdb
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U app -d appdb"]
      interval: 5s
      retries: 5

volumes:
  pgdata:'
echo "  [4/5] Write docker-compose.yml - done"
sleep 2

send_task "Write" "internal/api/handlers.go" 'package api

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/example/app/internal/db"
)

type Server struct {
	queries *db.Queries
	logger  *slog.Logger
}

func NewServer(queries *db.Queries, logger *slog.Logger) *Server {
	return &Server{queries: queries, logger: logger}
}

func (s *Server) HandleListUsers(w http.ResponseWriter, r *http.Request) {
	users, err := s.queries.ListUsers(r.Context())
	if err != nil {
		s.logger.Error("list users failed", "error", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

func (s *Server) HandleGetUser(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	user, err := s.queries.GetUserByID(r.Context(), id)
	if err != nil {
		s.logger.Error("get user failed", "error", err, "id", id)
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}'
echo "  [5/5] Write handlers.go - done"

echo ""
echo "All test tasks sent."
