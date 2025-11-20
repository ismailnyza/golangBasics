# Simple HTTP API

This is a simple HTTP API built with Go's standard library.

## Running the application

To run the application, execute the following command:

```bash
go run cmd/api/main.go
```

The server will start on port 8080.

## Testing the application

To test the application, you can use `curl`:

### Valid requests

**A-M names**
```bash
curl "http://localhost:8080/hello-world?name=Alice"
# Expected output: {"message":"Hello Alice"}
```

### Invalid requests

**N-Z names**
```bash
curl "http://localhost:8080/hello-world?name=Zoe"
# Expected output: {"error":"Invalid Input"}
```

**Empty name**
```bash
curl "http://localhost:8080/hello-world?name="
# Expected output: {"error":"Invalid Input"}
```

## Running the tests

To run the unit tests, execute the following command:

```bash
go test ./...
```