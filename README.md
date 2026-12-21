# Twivo Core

Twivo Core is a shared Go infrastructure library for applications that need database connections, caching, and dependency protection.

The repository centralizes infrastructure that is commonly duplicated across services: environment-based MongoDB and Redis setup, process-local caching backed by Redis, and named circuit breakers. It is designed to be modular, so applications can use the high-level cache API or initialize and access individual infrastructure packages directly.

## Features

- Shared MongoDB and Redis initialization.
- Reusable process-wide infrastructure clients.
- Named circuit breakers for external dependencies.
- Generic and Redis hash cache operations.
- Process-local cache lookup with Redis fallback.
- Negative-cache and cache backfill support.
- Docker Compose workflows for development, testing, and production.
- Automated tests for infrastructure behavior.

## Requirements

- Go 1.27 or later
- Docker Engine and Docker Compose
- Git

The required Go version is defined in `go.mod`.

## Quick Start

Clone the repository and create the local environment file:

```bash
git clone https://github.com/husseinayyed/twivo-core.git
cd twivo-core
cp infra/.env.example infra/.env
```

Update `infra/.env` with the credentials and connection values for your local environment, then start the development stack:

```bash
make dev
```

Keep real credentials out of version control. Docker Compose service names such as `mongodb` and `redis` are suitable for containers. Use `localhost` when connecting to these services from the host.

## Configuration

The Docker Compose environment uses the following variables:

| Variable | Purpose |
|---|---|
| `MONGO_USER` | MongoDB application username |
| `MONGO_PASSWORD` | MongoDB application password |
| `MONGO_URL` | MongoDB connection URL |
| `REDIS_PASS` | Redis password |
| `REDIS_URL` | Redis connection URL |

See `infra/.env.example` for the local defaults. MongoDB credentials are initialized only when its data volume is created; changing `.env` does not update an existing database volume.

## Bootstrap

Use `pkg/bootstrap` when an application needs shared MongoDB and Redis clients:

```go
import "github.com/husseinayyed/twivo-core/pkg/bootstrap"

if err := bootstrap.Run(); err != nil {
    log.Fatal().Err(err)
}

mongoClient := bootstrap.Mongo_Client
redisClient := bootstrap.Redis_Client
```

`Run` returns startup errors so callers can choose how to handle them. `MustRun` provides fail-fast startup for applications that should stop immediately when infrastructure initialization fails.

Both clients are initialized from the environment and shared through package-level variables.

## Caching

The `pkg/twivo` package provides high-level cache operations for generic values and Redis hashes:

```go
err := twivo.SetCache(ctx, "user:42", user, time.Minute)
value, err := twivo.GetCache(ctx, "user:42", time.Minute)

err = twivo.SetHashCache(ctx, "profile:42", time.Minute, profile)
profile, found, err := twivo.GetHashCache[Profile](ctx, "profile:42", time.Minute)
```

Cache operations use an in-process local cache for fast access and Redis as the shared backing store. A local cache miss falls back to Redis, and successful Redis reads may backfill the local cache. Missing keys can be marked locally to reduce repeated Redis lookups.

Redis hash APIs expect Go structs with Redis field tags:

```go
type Profile struct {
    Name string `redis:"name"`
    Age  int    `redis:"age"`
}
```

Cache operations accept a context and TTL. Applications should pass an appropriate context and handle cache errors explicitly.

For process-local-only caching or custom cache instances, use `pkg/cache`:

```go
cache := cache.NewManager()
cache.Set("key", "value", time.Minute)
value, found := cache.Get("key")
```

## Circuit Breakers

The default breaker registry is exposed by `breaker.Group`:

```go
value, err := breaker.Group.Execute("Redis", func() (any, error) {
    return redisClient.Ping(ctx).Result()
})

state := breaker.Group.State("Redis")
```

MongoDB and Redis integrations use named breakers. Applications that need additional services or independent breaker state can create a new registry with `breaker.NewGroup()` and register named breakers with `Registry.New()`.

## Lower-Level Packages

```go
import (
    "github.com/husseinayyed/twivo-core/pkg/bootstrap"
    "github.com/husseinayyed/twivo-core/pkg/breaker"
    "github.com/husseinayyed/twivo-core/pkg/cache"
    "github.com/husseinayyed/twivo-core/pkg/twivo"
)
```

| Package | Responsibility |
|---|---|
| `pkg/bootstrap` | Initialize MongoDB and Redis and expose shared clients |
| `pkg/db/mongo` | Create and ping MongoDB connections |
| `pkg/db/redis` | Create and ping Redis connections |
| `pkg/breaker` | Define and manage named circuit breakers |
| `pkg/cache` | Provide process-local caching and missing-key tracking |
| `pkg/twivo` | Provide Redis-backed generic and hash cache operations |

## Make Commands

| Command | Description |
|---|---|
| `make dev` | Start the development environment |
| `make dev-up` | Start development services without rebuilding |
| `make test` | Run tests |
| `make prod` | Start the production environment |
| `make down` | Stop development containers |
| `make dev-volumes-remove` | Remove development containers and data volumes |
| `make logs` | Follow development logs |
| `make shell` | Open a shell in the development container |
| `make shell-test` | Open a shell in the test container |
| `make build-dev` | Build the development image |
| `make build-test` | Build the test image |
| `make build-prod` | Build the production image |
| `make vendor` | Download dependencies into `vendor/` |
| `make help` | List available commands |

## Testing

Run the test suite:

```bash
make test
```

Tests can also be run locally with:

```bash
go test ./...
```

Use the Docker test workflow when MongoDB or Redis behavior needs the Compose test environment.

## Project Structure

```text
twivo-core/
├── infra/
│   └── Docker Compose and environment configuration
├── pkg/
│   ├── bootstrap/
│   ├── breaker/
│   ├── cache/
│   ├── db/
│   │   ├── mongo/
│   │   └── redis/
│   └── twivo/
├── Makefile
├── go.mod
└── README.md
```

## Project Status

Twivo Core is under active development.

## License

See [LICENSE](LICENSE).
