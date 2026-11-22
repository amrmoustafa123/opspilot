FROM golang:1.27.1-alpine AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download

COPY . .
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    rm -rf cmd/server/web && cp -r web cmd/server/web && \
    CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /opspilot ./cmd/server && \
    cd demo-projects/fieldworks-store && \
    CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /demo-store ./cmd/demo-store

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /opspilot /opspilot
COPY --from=builder /demo-store /demo-store
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/opspilot"]
