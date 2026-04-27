# GoWebKit

GoWebKit is an infrastructure toolkit for Go backend services. It provides common building blocks for HTTP and gRPC servers, template rendering, static asset serving, Redis, GORM, and slog-based logging. It is designed to help you bootstrap web services quickly or serve as a reusable foundation for application projects.

## Features

- Unified lifecycle management for multiple services with graceful shutdown
- HTTP server wrapper built on top of Echo v5
- Template rendering and static asset serving with support for both local files and embed.FS
- gRPC server startup and graceful stop support
- Redis initialization with connectivity verification
- GORM initialization, connection pool configuration, and slog logger integration
- Utility helpers for creating slog loggers

## Installation

```bash
go get github.com/zuozhehao/gowebkit
```

## When to Use This Project

GoWebKit is a good fit when you need:

- An application that runs both HTTP and gRPC services
- A unified graceful shutdown flow for multiple services
- Quick integration of Redis, GORM, and logging into a service project
- Template files and static assets embedded into the final binary

This project is a foundational toolkit, not a full application framework. It does not include features such as:

- Configuration center integration
- Authentication and authorization systems
- Business error code conventions
- Repository or domain-layer abstractions for ORM models

## Project Structure

```text
gowebkit/
├── cache/
│   └── redis/         # Redis client wrapper
├── database/          # GORM initialization and logger integration
├── logger/            # slog logger helpers
├── server/
│   ├── grpcx/         # gRPC server wrapper
│   ├── httpx/         # HTTP server, templates, static assets, and middleware helpers
│   └── server.go      # Multi-service lifecycle manager
├── go.mod
└── README.md
```

## Core Modules

### 1. server: Unified service lifecycle management

The [server](file:///d:/Code/Go/src/gowebkit/server/server.go#L1-L70) package defines a common interface for managed services:

```go
type Server interface {
    Start(ctx context.Context) error
    Stop(ctx context.Context) error
}
```

You can pass multiple services into `server.New(...)` and run them under a single context. When the context is canceled or a service exits, the manager will attempt to stop all services concurrently within the configured shutdown timeout.

```go
manager := server.New(5*time.Second, httpServer, grpcServer)
if err := manager.Run(ctx); err != nil {
    log.Fatal(err)
}
```

This is useful when HTTP, gRPC, and even your own background services should be treated as one application unit.

### 2. httpx: HTTP server wrapper

The [httpx](file:///d:/Code/Go/src/gowebkit/server/httpx/server.go#L1-L107) package provides a consistent way to build HTTP servers on top of Echo v5.

#### Create an HTTP server

```go
import (
    "net/http"

    "github.com/labstack/echo/v5"
    "github.com/labstack/echo/v5/middleware"
    "github.com/zuozhehao/gowebkit/server/httpx"
)

httpServer := httpx.New(":8080",
    httpx.WithMiddleware(middleware.Logger(), middleware.Recover()),
)

httpServer.GET("/", func(c *echo.Context) error {
    return c.String(http.StatusOK, "Hello, World!")
})
```

#### Available options

The current option helpers are:

- `WithMiddleware(...)`: register global middleware
- `WithValidator(...)`: set the request validator
- `WithRenderer(...)`: set the template renderer
- `WithErrorHandler(...)`: override the default error handler
- `WithStatic(...)`: mount static assets
- `WithLogger(...)`: set the Echo logger

### 3. Template rendering

Template rendering is implemented in [template.go](file:///d:/Code/Go/src/gowebkit/server/httpx/template.go#L1-L42).

It supports two sources:

- The local filesystem
- `embed.FS`

Templates are resolved using the `name + suffix` convention. For example:

- `name = "index"`
- `suffix = ".html"`

This resolves to `index.html`.

#### Load templates from local files

```go
renderer := httpx.NewTemplate("templates/*.html", ".html")

httpServer := httpx.New(":8080",
    httpx.WithRenderer(renderer),
)

httpServer.GET("/", func(c *echo.Context) error {
    return c.Render(http.StatusOK, "index", map[string]any{
        "Title": "Hello from templates",
    })
})
```

#### Load templates from embed.FS

```go
package main

import (
    "embed"
    "net/http"

    "github.com/labstack/echo/v5"
    "github.com/zuozhehao/gowebkit/server/httpx"
)

//go:embed templates/*.html
var templateFS embed.FS

func main() {
    renderer := httpx.NewTemplateFS(templateFS, "templates/*.html", ".html")

    httpServer := httpx.New(":8080",
        httpx.WithRenderer(renderer),
    )

    httpServer.GET("/", func(c *echo.Context) error {
        return c.Render(http.StatusOK, "index", map[string]any{
            "Title": "Hello from embed",
        })
    })
}
```

Notes:

- `NewTemplate(...)` uses the current working directory internally
- `NewTemplateFS(...)` uses the provided `fs.FS`
- Template parsing failures panic immediately, which makes this API suitable for application startup

### 4. Static asset mounting

[WithStatic](file:///d:/Code/Go/src/gowebkit/server/httpx/server.go#L79-L90) supports both:

- A string path
- An `fs.FS`

#### Use a local directory

```go
httpServer := httpx.New(":8080",
    httpx.WithStatic("/static", "public"),
)
```

#### Use embed.FS

```go
package main

import (
    "embed"

    "github.com/zuozhehao/gowebkit/server/httpx"
)

//go:embed public/*
var staticFS embed.FS

httpServer := httpx.New(":8080",
    httpx.WithStatic("/static", staticFS),
)
```

If the source type is neither `string` nor `fs.FS`, `WithStatic(...)` will panic.

### 5. httpx middleware helpers

The [middleware.go](file:///d:/Code/Go/src/gowebkit/server/httpx/middleware.go#L1-L14) file currently provides two helpers:

- `RecoverMiddleware(stackSize int)`
- `CORSMiddleware(allowOrigin []string)`

Example:

```go
httpServer := httpx.New(":8080",
    httpx.WithMiddleware(
        httpx.RecoverMiddleware(4<<10),
        httpx.CORSMiddleware([]string{"*"}),
    ),
)
```

### 6. grpcx: gRPC server wrapper

The [grpcx](file:///d:/Code/Go/src/gowebkit/server/grpcx/server.go#L1-L54) package wraps `grpc.Server` and implements the same `Start / Stop` lifecycle contract.

```go
import "github.com/zuozhehao/gowebkit/server/grpcx"

grpcServer := grpcx.New(":9090")

// Register gRPC services here
// pb.RegisterYourServiceServer(grpcServer, &yourService{})
```

On shutdown it first tries `GracefulStop()`. If the shutdown context expires, it falls back to `Stop()` for a hard stop.

### 7. cache/redis: Redis wrapper

The [redis](file:///d:/Code/Go/src/gowebkit/cache/redis/redis.go#L1-L43) package provides DSN-based initialization and verifies connectivity with `Ping` during startup.

```go
import "github.com/zuozhehao/gowebkit/cache/redis"

client, err := redis.New(ctx, "redis://localhost:6379/0")
if err != nil {
    return err
}
defer client.Close()

if err := client.Set(ctx, "key", "value", 10*time.Minute).Err(); err != nil {
    return err
}
```

### 8. database: GORM initialization

[database.New](file:///d:/Code/Go/src/gowebkit/database/database.go#L39-L67) is responsible for:

- Opening the database connection
- Configuring the connection pool
- Verifying database availability
- Returning the wrapped `DB`

Default configuration includes:

- `MaxIdleConn = 10`
- `MaxOpenConn = 100`
- `ConnMaxLifetime = 1h`
- `ConnMaxIdleTime = 5min`
- Singular table names
- Skipping default transactions
- Enabling prepared statements

```go
import (
    "github.com/zuozhehao/gowebkit/database"
    "gorm.io/driver/mysql"
)

db, err := database.New(
    ctx,
    mysql.Open("user:password@tcp(localhost:3306)/dbname?charset=utf8mb4&parseTime=True&loc=Local"),
)
if err != nil {
    return err
}
defer db.Close()
```

If you need to customize the defaults, use `WithConfig(...)`.

```go
db, err := database.New(
    ctx,
    mysql.Open(dsn),
    database.WithConfig(func(cfg *database.Config) {
        cfg.MaxOpenConn = 50
        cfg.MaxIdleConn = 10
    }),
)
```

### 9. database.Logger: GORM logger adapter

The [database/logger.go](file:///d:/Code/Go/src/gowebkit/database/logger.go#L1-L101) file provides a GORM-compatible `logger.Interface` backed by `slog`.

It supports:

- Regular SQL logs
- Slow query warnings
- SQL error logs

```go
import (
    "log/slog"
    "time"

    "github.com/zuozhehao/gowebkit/database"
    "gorm.io/driver/mysql"
    "gorm.io/gorm"
)

gormLogger := database.NewLogger(slog.LevelInfo, 200*time.Millisecond)

db, err := database.New(
    ctx,
    mysql.Open(dsn),
    database.WithConfig(func(cfg *database.Config) {
        cfg.GormConfig = &gorm.Config{
            Logger: gormLogger,
        }
    }),
)
```

### 10. logger: slog helpers

The [logger](file:///d:/Code/Go/src/gowebkit/logger/logger.go#L1-L38) package provides helpers for constructing loggers.

```go
import (
    "log/slog"

    kitlog "github.com/zuozhehao/gowebkit/logger"
)

log := kitlog.New(
    kitlog.NewTextHandler(slog.LevelInfo),
)

log.Info("server started", "port", 8080)
```

Default behavior:

- If no handler is provided, a text logger writing to stdout is created
- When source information is enabled, only the base filename is preserved instead of the full path

## Quick Start

The following example shows a minimal application running both HTTP and gRPC services:

```go
package main

import (
    "context"
    "log"
    "net/http"
    "os/signal"
    "syscall"
    "time"

    "github.com/labstack/echo/v5"
    "github.com/labstack/echo/v5/middleware"
    "github.com/zuozhehao/gowebkit/server"
    "github.com/zuozhehao/gowebkit/server/grpcx"
    "github.com/zuozhehao/gowebkit/server/httpx"
)

func main() {
    httpServer := httpx.New(":8080",
        httpx.WithMiddleware(middleware.Logger(), middleware.Recover()),
    )

    httpServer.GET("/", func(c *echo.Context) error {
        return c.String(http.StatusOK, "Hello from HTTP!")
    })

    grpcServer := grpcx.New(":9090")

    manager := server.New(5*time.Second, httpServer, grpcServer)

    ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
    defer stop()

    log.Println("starting servers...")
    if err := manager.Run(ctx); err != nil {
        log.Fatalf("server error: %v", err)
    }
}
```

## Recommended Integration Order

In a typical service project, a practical integration order is:

1. Initialize logging
2. Initialize the database
3. Initialize Redis
4. Create the HTTP server and register routes, middleware, templates, and static assets
5. Create the gRPC server and register protobuf services
6. Pass all services into `server.New(...)`
7. Use `signal.NotifyContext(...)` to trigger graceful shutdown

## Dependencies

Core dependencies include:

- [Echo v5](https://github.com/labstack/echo)
- [Redis Go Client](https://github.com/redis/go-redis)
- [gRPC](https://github.com/grpc/grpc-go)
- [GORM](https://github.com/go-gorm/gorm)
- [golang.org/x/sync](https://pkg.go.dev/golang.org/x/sync)

## License

MIT License

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.
