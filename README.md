# GoShield
> "Traffic Control for your API."

```text
   ______      _____ __    _      __    __
  / ____/___  / ___// /_  (_)__  / /___/ /
 / / __/ __ \ \__ \/ __ \/ / _ \/ / __  /
/ /_/ / /_/ /___/ / / / / /  __/ / /_/ /
\____/\____//____/_/ /_/_/\___/_/\__,_/
           GUARDING PORT :8080
```

GoShield is a high-performance **Reverse Proxy & Rate Limiter** written in Go. It sits in front of your backend services and protects them from traffic spikes using a **Distributed Token Bucket** algorithm powered by Redis.

## 🚀 Features

*   **Rate Limiting**: Limits requests to 10 requests per minute per IP (configurable).
*   **Race-Condition Free**: Uses Atomic **Redis Lua Scripts** for token management.
*   **Reverse Proxy**: Transparently forwards allowed traffic to your backend.
*   **Middleware Architecture**: Modular design for easy extensibility.
*   **Response Headers**: Adds `X-RateLimit-Remaining` and `Retry-After` headers.

## 🛠️ Tech Stack

*   **Language**: Go (Golang) 1.22+
*   **Storage**: Redis (via `go-redis/v9`)
*   **Proxy**: `net/http/httputil`
*   **Concurrency**: Atomic Lua Execution

## 📂 Project Structure

```
├── cmd
│   ├── proxy    # Main entry point for the GoShield Proxy
│   └── dummy    # A simple dummy backend for testing
├── internal
│   ├── limiter    # Token Bucket implementation (Go + Lua)
│   └── middleware # HTTP Middleware for rate limiting
├── pkg
│   └── redis      # Redis client wrapper
├── demo.sh        # Demonstration script
└── docker-compose.yml # Redis infrastructure
```

## 🏁 Getting Started

### Prerequisites

*   **Go** 1.22 or higher
*   **Docker** & **Docker Compose** (for Redis)

### Installation

1.  Clone the repository:
    ```bash
    git clone https://github.com/yourusername/GoShield.git
    cd GoShield
    ```

2.  Start the Redis infrastructure:
    ```bash
    docker-compose up -d
    ```

### Running the System

1.  **Start the Dummy Backend** (simulates your API):
    ```bash
    go run cmd/dummy/main.go
    ```
    *Runs on `:9095`*

2.  **Start the GoShield Proxy** (in a separate terminal):
    ```bash
    go run cmd/proxy/main.go
    ```
    *Runs on `:8080`*

## 🎮 Demo

Run the included demo script to see the rate limiter in action:

```bash
chmod +x demo.sh
./demo.sh
```

**Expected Output:**
*   **10 Requests**: `ALLOWED (200 OK)` (Green)
*   **Subsequent Requests**: `BLOCKED (429 Too Many Requests)` (Red)

## 🛡️ How It Works

1.  **Incoming Request**: The proxy intercepts a request to `localhost:8080`.
2.  **Rate Check**: The `limiter` executes a **Lua script** on Redis to check the client's IP.
    *   *Tokens available?* Decrement 1 and **Allow**.
    *   *No tokens?* **Block** and return `429`.
3.  **Forwarding**: If allowed, the request is proxied to the backend at `localhost:9095`.

## 📜 License

MIT
