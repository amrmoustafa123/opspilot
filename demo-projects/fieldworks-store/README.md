# Fieldworks Store

A standalone e-commerce sample with a Go API, embedded frontend, SQLite
persistence, and an in-process catalog cache.

## Run locally

```bash
go run ./cmd/demo-store
```

Open `http://localhost:8081`.

## Run with Docker Compose

```bash
docker compose up --build
```

Open `http://localhost:8081`. The `store-data` named volume persists SQLite.

## Configuration

| Variable | Default | Purpose |
|---|---|---|
| `APP_ADDR` | `:8081` | HTTP listen address |
| `DATABASE_PATH` | `./data/store.sqlite` | SQLite database path |
