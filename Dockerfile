# Multi-stage build for Go backend
FROM golang:1.21-alpine AS go-builder

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY *.go ./

# Build the Go application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o request-portal-backend .

# Frontend build stage
FROM node:18-alpine AS frontend-builder

WORKDIR /app

# Copy package files
COPY package.json package-lock.json* ./
RUN npm ci

# Copy source code
COPY . .

# Build frontend
RUN npm run build

# Final stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates git

WORKDIR /app

# Copy Go binary
COPY --from=go-builder /app/request-portal-backend .

# Copy frontend build (if serving static files)
COPY --from=frontend-builder /app/dist ./dist

EXPOSE 8080

CMD ["./request-portal-backend"]
