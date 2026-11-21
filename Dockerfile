FROM golang:alpine AS builder
WORKDIR /app
COPY . .
RUN rm -rf cmd/server/web && cp -r web cmd/server/web && \
    go mod tidy && CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /opspilot ./cmd/server

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /opspilot /opspilot
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/opspilot"]
