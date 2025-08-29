.PHONY: help install-backend install-frontend dev-backend dev-frontend dev build-backend build-frontend clean test-backend test-frontend docker-up docker-down deploy-backend deploy-frontend

help: ## Show this help message
	@echo "Status Page Application - Available Commands:"
	@echo ""
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

install-backend: ## Install Go backend dependencies
	@echo "Installing Go backend dependencies..."
	cd backend && go mod tidy

install-frontend: ## Install Node.js frontend dependencies
	@echo "Installing Node.js frontend dependencies..."
	cd frontend && npm install

install: install-backend install-frontend ## Install all dependencies

dev-backend: ## Start backend in development mode
	@echo "Starting Go backend..."
	cd backend && go run main.go

dev-frontend: ## Start frontend in development mode
	@echo "Starting Next.js frontend..."
	cd frontend && npm run dev

dev: ## Start both backend and frontend in development mode
	@echo "Starting both backend and frontend..."
	@make -j2 dev-backend dev-frontend

docker-up: ## Start backend and database with Docker
	@echo "Starting services with Docker..."
	cd backend && docker-compose up -d

docker-down: ## Stop Docker services
	@echo "Stopping Docker services..."
	cd backend && docker-compose down

docker-logs: ## View Docker logs
	@echo "Viewing Docker logs..."
	cd backend && docker-compose logs -f

build-backend: ## Build Go backend binary
	@echo "Building Go backend..."
	cd backend && go build -o main .

build-frontend: ## Build Next.js frontend
	@echo "Building Next.js frontend..."
	cd frontend && npm run build

build: build-backend build-frontend ## Build both backend and frontend

clean: ## Clean build artifacts
	@echo "Cleaning build artifacts..."
	cd backend && rm -f main
	cd frontend && rm -rf .next out

test-backend: ## Run Go backend tests
	@echo "Running Go backend tests..."
	cd backend && go test ./...

test-frontend: ## Run frontend tests and linting
	@echo "Running frontend tests and linting..."
	cd frontend && npm run lint && npm run build

test: test-backend test-frontend ## Run all tests

deploy-backend: ## Deploy backend to Railway (requires Railway CLI)
	@echo "Deploying backend to Railway..."
	cd backend && railway up

deploy-frontend: ## Deploy frontend to Vercel (requires Vercel CLI)
	@echo "Deploying frontend to Vercel..."
	cd frontend && vercel --prod

deploy: deploy-backend deploy-frontend ## Deploy both backend and frontend

setup-local: ## Set up local development environment
	@echo "Setting up local development environment..."
	@make install
	@make docker-up
	@echo "Local environment ready!"
	@echo "Backend: http://localhost:8080"
	@echo "Frontend: http://localhost:3000"
	@echo "WebSocket: ws://localhost:8080/ws"

status: ## Check service status
	@echo "Checking service status..."
	@echo "Backend health:"
	@curl -s http://localhost:8080/health || echo "Backend not running"
	@echo ""
	@echo "Docker services:"
	@cd backend && docker-compose ps

logs: ## View all logs
	@echo "Viewing all logs..."
	@make docker-logs
