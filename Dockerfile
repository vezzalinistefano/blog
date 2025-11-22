# ABOUTME: Multi-stage Dockerfile for Go blog with security hardening
# ABOUTME: Uses distroless final image and non-root user for minimal attack surface

#############################################
# Build Stage
#############################################
FROM golang:1.24.5-alpine AS builder

# Security: Create non-root user for build process
RUN adduser -D -s /bin/sh -u 1001 appuser

# Security: Install only necessary packages and clean up
RUN apk add --no-cache ca-certificates git tzdata && \
    apk upgrade && \
    rm -rf /var/cache/apk/*

# Security: Use non-root user for build
USER appuser

# Set working directory
WORKDIR /app

# Security: Copy go.mod and go.sum first for better layer caching
COPY --chown=appuser:appuser go.mod go.sum ./

# Download dependencies (this layer is cached unless go.mod/go.sum change)
RUN go mod download && \
    go mod verify

# Copy source code
COPY --chown=appuser:appuser . .

# Security: Build with security flags
# - CGO_ENABLED=0: Disable CGO for static binary
# - GOOS=linux: Ensure Linux target
# - Trimpath: Remove file system paths from executable
# - ldflags: Strip debug info and reduce binary size
RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags='-w -s -extldflags "-static"' \
    -a -installsuffix cgo \
    -o blog \
    ./cmd/blog

#############################################
# Final Stage - Distroless
#############################################
FROM gcr.io/distroless/static-debian12:nonroot AS final

# Security: Use non-root user (distroless nonroot user UID 65532)
USER 65532:65532

# Set working directory
WORKDIR /app

# Security: Copy only necessary files with proper ownership
COPY --from=builder --chown=65532:65532 /app/blog /app/blog
COPY --from=builder --chown=65532:65532 /app/web /app/web

# Security: Ensure timezone data is available
COPY --from=builder --chown=65532:65532 /usr/share/zoneinfo /usr/share/zoneinfo

# Security: Set environment variables for production
ENV BLOG_ENV=production \
    BLOG_LOG_LEVEL=info \
    BLOG_PORT=8080 \
    BLOG_HOST=0.0.0.0 \
    TZ=Europe/Rome

# Security: Expose only the necessary port
EXPOSE 8080

# Health check for container orchestration
HEALTHCHECK --interval=30s --timeout=5s --start-period=5s --retries=3 \
    CMD ["/app/blog", "-health-check"] || exit 1

# Security: Use exec form and run as non-root
ENTRYPOINT ["/app/blog"]
