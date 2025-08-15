.PHONY: help dev build clean test docker-up docker-down docker-build install-deps

# Default target
help:
	@echo "Available commands:"
	@echo "  dev          - Start development environment"
	@echo "  build        - Build both frontend and backend"
	@echo "  clean        - Clean build artifacts"
	@echo "  test         - Run tests"
	@echo "  docker-up    - Start all services with Docker Compose"
	@echo "  docker-down  - Stop all Docker services"
	@echo "  docker-build - Build Docker images"
	@echo "  install-deps - Install all dependencies"

# Development
dev:
	@echo "Starting development environment..."
	@docker-compose up -d mysql redis
	@echo "Waiting for services to be ready..."
	@sleep 5
	@echo "Starting backend and frontend..."
	@make dev-backend & make dev-frontend

dev-backend:
	@echo "Starting backend development server..."
	@cd server && go run main.go

dev-frontend:
	@echo "Starting frontend development server..."
	@cd client && npm run dev

# Build
build: build-backend build-frontend

build-backend:
	@echo "Building backend..."
	@cd server && go build -o ../bin/server main.go

build-frontend:
	@echo "Building frontend..."
	@cd client && npm run build

# Clean
clean:
	@echo "Cleaning build artifacts..."
	@rm -rf bin/
	@rm -rf client/.next/
	@rm -rf client/out/
	@rm -rf server/tmp/

# Test
test: test-backend test-frontend

test-backend:
	@echo "Running backend tests..."
	@cd server && go test ./...

test-frontend:
	@echo "Running frontend tests..."
	@cd client && npm test

# Docker
docker-up:
	@echo "Starting all services with Docker Compose..."
	@docker-compose up -d

docker-down:
	@echo "Stopping all Docker services..."
	@docker-compose down

docker-build:
	@echo "Building Docker images..."
	@docker-compose build

docker-logs:
	@docker-compose logs -f

# Dependencies
install-deps: install-backend-deps install-frontend-deps

install-backend-deps:
	@echo "Installing backend dependencies..."
	@cd server && go mod download

install-frontend-deps:
	@echo "Installing frontend dependencies..."
	@cd client && npm install

# Database
db-init:
	@echo "Initializing database..."
	@docker-compose exec mysql mysql -u root -p < scripts/init.sql

db-reset:
	@echo "Resetting database..."
	@docker-compose exec mysql mysql -u root -p -e "DROP DATABASE IF EXISTS wavecho;"
	@make db-init

# Linting and formatting
lint: lint-backend lint-frontend

lint-backend:
	@echo "Linting backend code..."
	@cd server && go fmt ./...
	@cd server && go vet ./...

lint-frontend:
	@echo "Linting frontend code..."
	@cd client && npm run lint

# Production
prod-up:
	@echo "Starting production environment..."
	@docker-compose -f docker-compose.yml up -d

prod-down:
	@echo "Stopping production environment..."
	@docker-compose -f docker-compose.yml down

# Health check
health:
	@echo "Checking service health..."
	@curl -f http://localhost:8080/api/health || echo "Backend is not responding"
	@curl -f http://localhost:3000 || echo "Frontend is not responding"