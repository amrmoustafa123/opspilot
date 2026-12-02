FROM golang:1.27.1-alpine AS builder
WORKDIR /app
RUN apk add --no-cache git
ARG GIT_COMMIT=unknown
ARG BUILD_TIME=unknown

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download

COPY . .
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    COMMIT="$GIT_COMMIT"; \
    if [ "$COMMIT" = "unknown" ] || [ -z "$COMMIT" ]; then COMMIT=$(git rev-parse --short=7 HEAD 2>/dev/null || echo unknown); fi; \
    BTIME="$BUILD_TIME"; \
    if [ "$BTIME" = "unknown" ] || [ -z "$BTIME" ]; then BTIME=$(date -u +'%Y-%m-%dT%H:%M:%SZ'); fi; \
    CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w -X main.buildCommit=${COMMIT} -X main.buildTime=${BTIME}" -o /opspilot ./cmd/server && \
    cd demo-projects/fieldworks-store && \
    CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /demo-store ./cmd/demo-store

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /opspilot /opspilot
COPY --from=builder /demo-store /demo-store
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/opspilot"]
