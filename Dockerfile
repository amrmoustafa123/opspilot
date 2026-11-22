FROM golang:1.27.1-alpine AS builder
WORKDIR /app
ARG GIT_COMMIT=unknown
ARG BUILD_TIME=unknown

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download

COPY . .
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w -X main.buildCommit=${GIT_COMMIT} -X main.buildTime=${BUILD_TIME}" -o /opspilot ./cmd/server && \
    cd demo-projects/fieldworks-store && \
    CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /demo-store ./cmd/demo-store

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /opspilot /opspilot
COPY --from=builder /demo-store /demo-store
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/opspilot"]
