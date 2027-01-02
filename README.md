
# AP1 Assignment 2 – Concurrent Web Server

## Description

A concurrent HTTP server written in Go using the standard library.

The server stores string key-value pairs in memory and provides
a JSON REST API.

## Requirements

- Go 1.22 or newer
- Go standard library only

## Run the server

From the assignment2 directory:

```bash
go run .
```

The server listens on port 8080.

## API Endpoints

### 1. POST /data

Create a key-value pair.

```bash
curl -i -X POST localhost:8080/data \
-H "Content-Type: application/json" \
-d '{"key":"k1","value":"v1"}'
```

Expected status: 201 Created.

### 2. GET /data

Get all stored pairs.

```bash
curl -i localhost:8080/data
```

### 3. GET /data/{key}

Get one pair.

```bash
curl -i localhost:8080/data/k1
```

### 4. DELETE /data/{key}

Delete a pair.

```bash
curl -i -X DELETE localhost:8080/data/k1
```

### 5. GET /stats

Get server statistics.

```bash
curl -i localhost:8080/stats
```

## Error examples

Invalid JSON:

```bash
curl -i -X POST localhost:8080/data \
-H "Content-Type: application/json" \
-d '{"key":"k1"}'
```

Unknown key:

```bash
curl -i localhost:8080/data/unknown
```

Wrong method:

```bash
curl -i -X PUT localhost:8080/data
```

Unknown path:

```bash
curl -i localhost:8080/unknown
```

## Race detector test

Terminal 1:

```bash
go run -race .
```

Terminal 2:

```bash
go run ./cmd/load
```

The load generator starts 50 goroutines.
Each goroutine sends 20 POST requests.

Total: 1000 POST requests.

The GET /stats request is counted separately.

The final implementation should report no data races.

## Code formatting and checks

```bash
gofmt -w .
go vet ./...
go run .
```

