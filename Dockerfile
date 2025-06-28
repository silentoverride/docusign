# Auto-generated Dockerfile file.
# See https://gowebly.org for more information.

FROM golang:1.24-alpine AS builder

# Move to working directory (/build).
WORKDIR /build

# Copy and download dependency using go mod.
COPY go.mod go.sum ./
RUN go mod download

# Copy your code into the container.
COPY . .

# Tidy the Go modules to ensure go.sum is correct.
RUN go mod tidy

# Set necessary environment variables and build your project.
ENV CGO_ENABLED=0 GIN_MODE=release
RUN go build -ldflags="-s -w" -o gowebly_gin

FROM alpine:latest

# Add curl for health checks.
RUN apk --no-cache add curl

# Copy project's binary and templates from /build to the new container.
COPY --from=builder /build/gowebly_gin /
COPY --from=builder /build/static /static


# Set entry point.
ENTRYPOINT ["/gowebly_gin"]
