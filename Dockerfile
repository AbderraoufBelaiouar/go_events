# Build stage
FROM golang:latest AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . ./
RUN go build -o /tmp/main ./cmd/api/

# Final stage for development with Air
FROM golang:latest

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . ./

# Install Air for live reloading with the correct module path
RUN go install github.com/air-verse/air@latest

# Your other steps (mkdir, ports, etc.)
EXPOSE 8080
CMD ["air"]
