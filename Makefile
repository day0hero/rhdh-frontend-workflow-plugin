.PHONY: build test clean run docker-build docker-run

# Build the Go backend
build:
	go build -o bin/request-portal-backend .

# Run tests
test:
	go test ./...

# Clean build artifacts
clean:
	rm -rf bin/ dist/ node_modules/

# Run the backend server
run:
	go run main.go git.go workflow.go

# Build Docker image
docker-build:
	docker build -t request-portal-plugin:latest .

# Run Docker container
docker-run:
	docker run -p 8080:8080 \
		-e REQUEST_PORTAL_GIT_REPO=$(REQUEST_PORTAL_GIT_REPO) \
		-e REQUEST_PORTAL_GIT_BRANCH=$(REQUEST_PORTAL_GIT_BRANCH) \
		-e GIT_TOKEN=$(GIT_TOKEN) \
		request-portal-plugin:latest

# Install Go dependencies
deps:
	go mod download
	go mod tidy

# Install frontend dependencies
frontend-deps:
	npm install

# Build frontend
frontend-build:
	npm run build

# Format Go code
fmt:
	go fmt ./...

# Lint Go code
lint:
	golangci-lint run
