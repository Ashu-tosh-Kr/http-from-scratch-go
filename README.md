# HTTP Server from Scratch in Go

A simple HTTP server built from scratch using Go's TCP primitives (no `net/http` package). This server parses the http request without a library and then it responds with an echo(but it is capable of handling using a custom handler)  - I built is as a fun learning execise! 

## Quick Start

**1. Clone and run the server:**
```bash
git clone https://github.com/Ashu-tosh-Kr/http-from-scratch-go.git
cd http-from-scratch-go
go run cmd/httpserver/main.go
```

You should see:
```
Server started on port 3009
```

**2. Test it with curl in another terminal:**

```bash
# Send a simple message
curl -X POST -d "Hello World" http://localhost:3009

# Response: Hello World!
```

```bash
# Send JSON data
curl -X POST -H "Content-Type: application/json" -d '{"name":"John","age":30}' http://localhost:3009

# Response: {"name":"John","age":30}
```

```bash
# GET request (no body)
curl http://localhost:3009/some/path

# Response: (empty, since GET has no body)
```

**3. Stop the server with Ctrl+C**

## How It Works

This server is an "echo server" - it reads your HTTP request and sends back the request body as the response. Here's what happens:

1. **You send**: `curl -d "test message" http://localhost:3009`
2. **Server receives**: HTTP request with "test message" in the body
3. **Server responds**: HTTP 200 OK with "test message" as the response body

## What Makes This Special?

- **No net/http package** - Built directly on TCP connections
- **Pure Go implementation** - Parses HTTP requests manually
- **Educational** - See exactly how HTTP protocol works
- **Concurrent** - Handles multiple requests simultaneously

## Debugging

Want to see what the server receives? Use the debug version:

```bash
# Terminal 1: Run debug server
go run cmd/tcplistener/main.go

# Terminal 2: Send a request
curl -X POST -d "debug this" http://localhost:3009
```

The debug server will print detailed information about the HTTP request it receives.

## Project Structure

```
cmd/httpserver/    # The main echo server
cmd/tcplistener/   # Debug version that prints request details  
internal/          # HTTP parsing logic
├── request/       # Parse incoming HTTP requests
├── response/      # Generate HTTP responses
├── headers/       # Handle HTTP headers
└── server/        # TCP server implementation
```

## Requirements

- Go 1.19+ (uses Go modules)

---

**Try it now:** `git clone https://github.com/Ashu-tosh-Kr/http-from-scratch-go.git && cd http-from-scratch-go && go run cmd/httpserver/main.go`