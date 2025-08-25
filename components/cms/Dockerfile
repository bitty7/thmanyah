# syntax=docker/dockerfile:1

# Build stage
FROM golang:1.22-alpine AS builder
WORKDIR /app

# Install build tools
RUN apk add --no-cache git ca-certificates && update-ca-certificates

# Cache deps
COPY go.mod go.sum ./
RUN go mod download

# Copy source
COPY . .

# Build CMS for native arch
RUN CGO_ENABLED=0 GOOS=linux go build -o /cms ./components/cms/main.go

# Runtime stage
FROM gcr.io/distroless/base-debian12:nonroot
WORKDIR /

# App binary
COPY --from=builder /cms /cms

# Expose CMS port
EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["/cms"]
