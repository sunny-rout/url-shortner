# ── Stage 1: Build ───────────────────────────────────────────
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Create a non-root user in the builder stage
# We'll copy this user into the final image
# -D = no password  -u = uid  -g = gid  -H = no home dir  -s = no shell
RUN addgroup -g 1001 -S appgroup && \
    adduser  -u 1001 -S appuser -G appgroup \
             -H -s /sbin/nologin

# Copy dependency files first (layer cache — only re-downloads if go.mod changes)
COPY go.mod go.sum ./
RUN go mod download

# Copy source and build
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o url-shortener .

# ── Stage 2: Run ─────────────────────────────────────────────
# scratch = empty base image, results in ~10MB final image
FROM scratch

# Copy timezone data — needed if your app uses time.LoadLocation()
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo

# Copy CA certificates — needed for HTTPS outbound calls
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

# Copy passwd and group files — required so the USER instruction works in scratch
# Without these files, scratch has no concept of users at all
COPY --from=builder /etc/passwd /etc/passwd
COPY --from=builder /etc/group  /etc/group

# Copy the compiled binary — owned by appuser
COPY --from=builder --chown=appuser:appgroup /app/url-shortener /url-shortner

# Switch to non-root user
# From this point on, everything runs as uid 1001
USER appuser


EXPOSE 8080
ENTRYPOINT ["/url-shortner"]
