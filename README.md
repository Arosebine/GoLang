# Go Server

A starter Go REST API using Gin and MongoDB's official Go Driver v2.

## Requirements

- Go 1.23 or newer
- MongoDB running locally or a MongoDB Atlas connection string

## Setup

1. Copy `.env.example` to `.env`.
2. Set `MONGODB_URI` and `DB_NAME`.
3. Install dependencies and run:

```bash
go mod tidy
go run ./cmd
```

The API listens on `http://localhost:5000` by default.

## Routes

- `GET /` — basic server status
- `GET /api/v1/health` — checks the MongoDB connection

## Notes

- `.env` is ignored by Git. Do not commit credentials.
- The server handles SIGINT/SIGTERM and attempts a graceful HTTP and MongoDB shutdown.
- MongoDB multi-document transactions require a replica set or sharded cluster; a standalone MongoDB server does not support them.
