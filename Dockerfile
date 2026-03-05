# Build stage
FROM golang:alpine AS builder

WORKDIR /app

# Copy go mod and sum files
COPY go.mod go.sum ./

# Download all dependencies
RUN go mod download

# Copy the source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -o monocle .

# Final stage
FROM node:22-alpine

WORKDIR /app

# Install git and openssh which are required by Nx for affected commands
RUN apk add --no-cache git openssh

# Copy the binary from the builder stage
COPY --from=builder /app/monocle /usr/local/bin/monocle

# Ensure the binary is executable
RUN chmod +x /usr/local/bin/monocle

# Monocle requires npx nx, so we ensure the environment is ready
# (node and npm are already provided by the base image)

# By default, we keep the shell as the entrypoint so GitLab CI can run its scripts.
# Monocle is already in /usr/local/bin.
