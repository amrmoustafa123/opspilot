FROM golang:1.27.1-alpine AS builder
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /fieldworks ./cmd/demo-store

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /fieldworks /fieldworks
ENV DATABASE_PATH=/data/store.sqlite APP_ADDR=:8081
EXPOSE 8081
ENTRYPOINT ["/fieldworks"]
