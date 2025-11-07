# Formance Ledger Codebase Exploration Report

## Executive Summary
Formance Ledger is a programmable financial core ledger built in Go that provides atomic multi-postings transactions, account-based modeling, and programmatic scripting via NumScript DSL. The codebase uses chi v5 for HTTP routing, PostgreSQL with Bun ORM for storage, and Uber FX for dependency injection.

---

## 1. Main Directory Structure and Organization

### Root Level Architecture
```
/home/user/ledger/
├── cmd/                          # CLI commands and entry points
│   ├── serve.go                 # HTTP server startup
│   ├── worker.go                # Async worker process
│   ├── config.go                # Configuration loading
│   └── root.go                  # Root command definition
├── internal/                     # Core application logic (not exported)
│   ├── api/                     # HTTP API layer
│   ├── controller/              # Business logic controllers
│   ├── storage/                 # Data persistence layer
│   ├── machine/                 # NumScript VM/compiler
│   ├── replication/             # Event replication/export
│   ├── tracing/                 # OpenTelemetry integration
│   ├── bus/                     # Event bus
│   ├── worker/                  # Async job processing
│   └── *.go                     # Core models (ledger, transaction, account, etc.)
├── pkg/                          # Publicly exported packages
│   ├── client/                  # Generated SDK client
│   ├── testserver/              # Test utilities
│   ├── features/                # Feature flags
│   ├── generate/                # Code generation utilities
│   └── assets/                  # Static assets
├── test/                         # Integration and performance tests
│   ├── e2e/                     # End-to-end tests
│   ├── migrations/              # Migration tests
│   ├── performance/             # Performance/load tests
│   └── stress/                  # Stress tests
├── docs/                         # Documentation
├── deployments/                  # Deployment configs
├── openapi.yaml                 # OpenAPI 3.0.3 specification
├── main.go                      # Entry point
└── go.mod/go.sum               # Dependency management
```

### Key Technologies
- **Language**: Go 1.24.4
- **Web Framework**: chi v5.2.3 (router)
- **ORM**: Uptrace Bun v1.2.15 (with PostgreSQL dialect)
- **Dependency Injection**: Uber FX v1.24.0
- **Testing**: Ginkgo v2.23.4, Gomega v1.37.0
- **Authentication**: go-libs/v3/auth (OAuth2 support)
- **Observability**: OpenTelemetry (traces, metrics, logs)
- **Event Bus**: Watermill v1.5.1
- **Scripting**: Custom NumScript DSL + ANTLR4 parser

---

## 2. HTTP Handlers/Controllers Location

### API Layer Structure
**Location**: `/home/user/ledger/internal/api/`

```
internal/api/
├── module.go                    # Dependency injection configuration
├── router.go                    # Main router factory (delegates to v1/v2)
├── v1/                          # Legacy API version
│   ├── routes.go               # Route definitions
│   ├── controllers_*.go        # Individual endpoint handlers
│   ├── middleware_*.go         # V1-specific middleware
│   └── utils.go                # Helper functions (pagination, commands)
├── v2/                          # Current API version
│   ├── routes.go               # Route definitions
│   ├── controllers_*.go        # Individual endpoint handlers
│   └── common.go               # Shared utilities
├── common/                      # Shared API utilities
│   ├── middleware_resolver.go  # Ledger resolution middleware
│   ├── middleware_logid.go     # Request ID injection
│   ├── context.go              # Context utilities
│   ├── errors.go               # Common error handling
│   └── pagination.go           # Pagination configuration
└── bulking/                     # Bulk operation support
```

### Endpoint Handler Pattern

**Example**: `/home/user/ledger/internal/api/v1/controllers_transactions_create.go`

```go
func createTransaction(w http.ResponseWriter, r *http.Request) {
    l := common.LedgerFromContext(r.Context())
    
    // 1. Parse request body
    payload := CreateTransactionRequest{}
    if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
        api.BadRequest(w, common.ErrValidation, errors.New("invalid transaction format"))
        return
    }
    
    // 2. Validate input
    // 3. Call business logic via controller
    _, res, err := l.CreateTransaction(r.Context(), getCommandParameters(r, ...))
    
    // 4. Handle errors with proper HTTP status codes
    // 5. Return response
    api.Ok(w, []any{mapTransactionToV1(res.Transaction)})
}
```

### Route Registration Pattern (V1)
**Location**: `/home/user/ledger/internal/api/v1/routes.go`

```go
func NewRouter(systemController, authenticator, version, debug) chi.Router {
    router := chi.NewMux()
    
    router.Get("/_info", GetInfo(systemController, version))
    
    router.Group(func(router chi.Router) {
        router.Use(auth.Middleware(authenticator))  // Auth middleware
        
        router.Route("/{ledger}", func(router chi.Router) {
            router.Use(autoCreateMiddleware(...))  // Auto-create ledger
            router.Use(common.LedgerMiddleware(...))  // Load ledger controller
            
            // Ledger endpoints
            router.Get("/_info", getLedgerInfo)
            router.Get("/stats", getStats)
            router.Get("/logs", getLogs)
            
            // Account endpoints
            router.Get("/accounts", listAccounts)
            router.Head("/accounts", countAccounts)
            router.Post("/accounts/{address}/metadata", addAccountMetadata)
            
            // Transaction endpoints
            router.Post("/transactions", createTransaction)
            router.Get("/transactions/{id}", readTransaction)
            router.Post("/transactions/{id}/revert", revertTransaction)
            
            // Balance endpoints
            router.Get("/balances", getBalances)
            router.Get("/aggregate/balances", getBalancesAggregated)
        })
    })
    
    return router
}
```

### V2 Improvements
V2 routes (`/v2`) introduce:
- Enhanced structure with nested routing
- Ledger management endpoints (create, read, delete)
- Explicit ledger creation (not auto-created)
- Pipeline/exporter management
- Bulk operations support
- Better pagination/filtering

---

## 3. Services and Business Logic Location

### Controller Architecture

#### System Controller (Multi-Ledger Manager)
**Location**: `/home/user/ledger/internal/controller/system/`

**Responsibility**: Manages multiple ledgers and system-wide operations

**Interface Methods**:
```go
type Controller interface {
    // Ledger management
    GetLedgerController(ctx, name) (ledgercontroller.Controller, error)
    GetLedger(ctx, name) (*Ledger, error)
    ListLedgers(ctx, query) (*Cursor[Ledger], error)
    CreateLedger(ctx, name, configuration) error
    UpdateLedgerMetadata(ctx, name, metadata) error
    
    // Replication (exporters, pipelines)
    ListExporters(ctx) (*Cursor[Exporter], error)
    CreateExporter(ctx, configuration) (*Exporter, error)
    ListPipelines(ctx) (*Cursor[Pipeline], error)
    CreatePipeline(ctx, configuration) (*Pipeline, error)
    // ... more pipeline methods
}
```

**Key Implementation**: `/home/user/ledger/internal/controller/system/controller.go`

#### Ledger Controller (Single-Ledger Operations)
**Location**: `/home/user/ledger/internal/controller/ledger/`

**Responsibility**: Handles operations within a single ledger

**Interface Methods**:
```go
type Controller interface {
    // Info
    Info() Ledger
    IsDatabaseUpToDate(ctx) (bool, error)
    GetMigrationsInfo(ctx) ([]migrations.Info, error)
    GetStats(ctx) (Stats, error)
    
    // Account operations
    GetAccount(ctx, query) (*Account, error)
    ListAccounts(ctx, query) (*Cursor[Account], error)
    CountAccounts(ctx, query) (int, error)
    
    // Transaction operations
    ListTransactions(ctx, query) (*Cursor[Transaction], error)
    CountTransactions(ctx, query) (int, error)
    GetTransaction(ctx, query) (*Transaction, error)
    CreateTransaction(ctx, parameters) (*Log, *CreatedTransaction, error)
    RevertTransaction(ctx, parameters) (*Log, *RevertedTransaction, error)
    
    // Metadata operations
    SaveTransactionMetadata(ctx, parameters) (*Log, error)
    SaveAccountMetadata(ctx, parameters) (*Log, error)
    DeleteTransactionMetadata(ctx, parameters) (*Log, error)
    DeleteAccountMetadata(ctx, parameters) (*Log, error)
    
    // Balance operations
    GetVolumesWithBalances(ctx, query) (*Cursor[...], error)
    GetAggregatedBalances(ctx, query) (BalancesByAssets, error)
    
    // Import/Export
    Import(ctx, stream chan Log) error
    Export(ctx, writer ExportWriter) error
}
```

**Key Implementation**: `/home/user/ledger/internal/controller/ledger/controller_default.go`

### Business Logic Layers

1. **API Layer** (`internal/api/v1/*.go`, `internal/api/v2/*.go`)
   - Parse HTTP requests
   - Validate input
   - Call controllers
   - Format responses
   - Handle HTTP errors

2. **Controller Layer** (`internal/controller/`)
   - Orchestrate operations
   - Apply business rules
   - Handle NumScript compilation
   - Manage transactions via storage layer
   - Emit events

3. **Storage Layer** (`internal/storage/`)
   - Query execution via Bun ORM
   - Database schema management
   - Index management
   - Migration execution

---

## 4. Authentication/Middleware Implementation

### Authentication Flow
**Location**: `/home/user/ledger/cmd/serve.go` (lines 96, 194)

```go
// Authentication is configured via go-libs
auth.FXModuleFromFlags(cmd),  // Dependency injection
auth.AddFlags(cmd.Flags())     // Command-line flags
```

**Middleware Stack** (`internal/api/router.go` lines 48-86):

```go
mux.Use(
    cors.New(cors.Options{...}).Handler,
    common.LogID(),                           // Request ID
    middleware.RequestLogger(api.NewLogFormatter()),
    service.OTLPMiddleware("ledger", debug), // Tracing
    otelchimetric.NewRequestDurationMillis(...),
    otelchimetric.NewRequestInFlight(...),
    otelchimetric.NewResponseSizeBytes(...),
    func(next http.Handler) http.Handler {
        // Panic recovery with proper error handling
    },
)
```

### Auth Middleware
**Location**: `/home/user/ledger/internal/api/v1/routes.go` (line 33)

```go
router.Group(func(router chi.Router) {
    router.Use(auth.Middleware(authenticator))  // OAuth2/JWT verification
    
    router.Route("/{ledger}", func(router chi.Router) {
        router.Use(autoCreateMiddleware(...))  // Auto-create if doesn't exist
        router.Use(common.LedgerMiddleware(...))  // Load ledger controller
        // ... protected routes
    })
})
```

### Custom Middleware Examples

#### 1. Ledger Resolution Middleware
**Location**: `/home/user/ledger/internal/api/common/middleware_resolver.go`

```go
func LedgerMiddleware(
    backend system.Controller,
    resolver func(*Request) string,
    tracer trace.Tracer,
    excludePathFromSchemaCheck ...string,
) func(http.Handler) http.Handler {
    return func(handler http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            // 1. Resolve ledger name from request
            name := resolver(r)
            
            // 2. Fetch ledger controller from system controller
            l, err := backend.GetLedgerController(ctx, name)
            
            // 3. Check schema is up-to-date
            isUpToDate, err := l.IsDatabaseUpToDate(ctx)
            if !isUpToDate {
                api.BadRequest(w, ErrOutdatedSchema, ...)
                return
            }
            
            // 4. Store in context
            ctx = ContextWithLedger(ctx, l)
            handler.ServeHTTP(w, r.WithContext(ctx))
        })
    }
}
```

**Usage**: 
```go
ctx := common.LedgerFromContext(r.Context())  // Retrieve in handler
```

#### 2. Auto-Create Ledger Middleware
**Location**: `/home/user/ledger/internal/api/v1/middleware_auto_create_ledger.go`

```go
func autoCreateMiddleware(backend system.Controller, tracer trace.Tracer) func(http.Handler) http.Handler {
    return func(handler http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            ledgerName := chi.URLParam(r, "ledger")
            
            // Try to get ledger; if not found, create it
            if _, err := backend.GetLedger(ctx, ledgerName); err != nil {
                if !postgres.IsNotFoundError(err) {
                    return err
                }
                // Create ledger with default config
                if err := backend.CreateLedger(ctx, ledgerName, ledger.Configuration{
                    Bucket: ledgerName,
                }); err != nil {
                    return err
                }
            }
            handler.ServeHTTP(w, r)
        })
    }
}
```

#### 3. Request ID Logging
**Location**: `/home/user/ledger/internal/api/common/middleware_logid.go`

```go
func LogID() func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            requestID := generateRequestID()
            ctx := context.WithValue(r.Context(), "request-id", requestID)
            w.Header().Set("X-Request-ID", requestID)
            next.ServeHTTP(w, r.WithContext(ctx))
        })
    }
}
```

### Command Parameters Pattern
**Location**: `/home/user/ledger/internal/api/v1/utils.go`

```go
func getCommandParameters[INPUT any](r *http.Request, input INPUT) ledgercontroller.Parameters[INPUT] {
    dryRun := r.URL.Query().Get("preview") == "YES"
    idempotencyKey := r.Header.Get("Idempotency-Key")
    
    return ledgercontroller.Parameters[INPUT]{
        DryRun:         dryRun,
        IdempotencyKey: idempotencyKey,
        Input:          input,
    }
}
```

### Error Handling
**Location**: `/home/user/ledger/internal/api/common/errors.go`

```go
const (
    ErrConflict            = "CONFLICT"
    ErrInsufficientFund    = "INSUFFICIENT_FUND"
    ErrValidation          = "VALIDATION"
    ErrAlreadyRevert       = "ALREADY_REVERT"
    ErrNoPostings          = "NO_POSTINGS"
    ErrCompilationFailed   = "COMPILATION_FAILED"
    ErrBulkSizeExceeded    = "BULK_SIZE_EXCEEDED"
    ErrLedgerAlreadyExists = "LEDGER_ALREADY_EXISTS"
)

func HandleCommonErrors(w http.ResponseWriter, r *http.Request, err error) {
    switch {
    case errors.Is(err, postgres.ErrTooManyClient{}):
        api.WriteErrorResponse(w, http.StatusServiceUnavailable, api.ErrorInternal, err)
    default:
        InternalServerError(w, r, err)
    }
}
```

---

## 5. Configuration Files Location

### Configuration Structure
**Entry Point**: `/home/user/ledger/cmd/config.go`

**Loading Pattern**:
```go
type ServeCommandConfig struct {
    commonConfig `mapstructure:",squash"`
    WorkerConfiguration `mapstructure:",squash"`
    
    Bind string `mapstructure:"bind"`
    BallastSizeInBytes uint `mapstructure:"ballast-size"`
    NumscriptCacheMaxCount uint `mapstructure:"numscript-cache-max-count"`
    AutoUpgrade bool `mapstructure:"auto-upgrade"`
    BulkMaxSize int `mapstructure:"bulk-max-size"`
    DefaultPageSize uint64 `mapstructure:"default-page-size"`
    MaxPageSize uint64 `mapstructure:"max-page-size"`
    WorkerEnabled bool `mapstructure:"worker"`
}
```

### Configuration Sources (in order of precedence)
1. **Command-line flags** (`cmd/serve.go` lines 174-187)
   ```go
   cmd.Flags().String(BindFlag, "0.0.0.0:3068", "API bind address")
   cmd.Flags().Uint(BallastSizeInBytesFlag, 0, "Ballast size in bytes")
   cmd.Flags().Bool(AutoUpgradeFlag, false, "Automatically upgrade all schemas")
   cmd.Flags().Int(BulkMaxSizeFlag, 100, "Bulk max size")
   cmd.Flags().Uint64(MaxPageSizeFlag, 100, "Max page size")
   cmd.Flags().Uint64(DefaultPageSizeFlag, 15, "Default page size")
   ```

2. **Environment variables**
   - Via Viper: automatically maps flags to env vars (e.g., `LEDGER_BIND`)
   - Standard flags like `--database-*` managed by go-libs

3. **Go-libs Standard Flags**
   - `bunconnect.AddFlags(cmd.Flags())` - Database connection
   - `otlp.AddFlags(cmd.Flags())` - OpenTelemetry
   - `auth.AddFlags(cmd.Flags())` - Authentication
   - `publish.AddFlags(...)` - Event publishing

### Database Configuration
**Handled by**: `go-libs/v3/bun/bunconnect`

```go
connectionOptions, err := bunconnect.ConnectionOptionsFromFlags(cmd)
```

**Typical Environment Variables**:
```bash
DATABASE_URL=postgres://user:pass@localhost:5432/ledger
POSTGRES_HOST=localhost
POSTGRES_PORT=5432
POSTGRES_USER=root
POSTGRES_PASSWORD=password
POSTGRES_DB=ledger
```

### Server Configuration
**Location**: `/home/user/ledger/cmd/serve.go` (lines 117-129)

```go
api.Module(api.Config{
    Version:    Version,
    Debug:      service.IsDebug(cmd),
    Bulk: api.BulkConfig{
        MaxSize:  cfg.BulkMaxSize,      // default 100
        Parallel: cfg.BulkParallel,     // default 10
    },
    Pagination: common.PaginationConfig{
        MaxPageSize:     cfg.MaxPageSize,     // default 100
        DefaultPageSize: cfg.DefaultPageSize, // default 15
    },
    Exporters: cfg.ExperimentalExporters,
})
```

### Command Structure
**Main Commands** (`cmd/root.go`):
- `serve` - Start HTTP server
- `worker` - Start async worker process
- `buckets upgrade` - Upgrade bucket schemas
- `docs` - Generate documentation

---

## 6. Database Migrations Handling

### Migration System
**Type**: Code-based SQL migrations using `github.com/formancehq/go-libs/v3/migrations`

**Location**: `/home/user/ledger/internal/storage/bucket/migrations/`

### Migration Structure

Each migration is a numbered directory with SQL files:

```
migrations/
├── 0-init-schema/
│   ├── up.sql
│   ├── down.sql (optional)
│   └── up_tests_before.sql (optional test setup)
├── 1-fix-trigger/
├── ...
├── 40-refine-columns-types/
│   └── up.sql
```

**Example Migration** (`14-transaction-reference-index/up.sql`):
```sql
create unique index {{ if not .Transactional }}concurrently{{end}} 
transactions_reference2 on "{{.Schema}}".transactions 
(ledger, reference) where reference <> '';
```

### Migration Features

1. **Template Support**
   - `{{.Schema}}` - Replaced with actual schema name
   - `{{.Transactional}}` - Indicates transactional context
   - Allows parameterization for multi-tenant scenarios

2. **Automated Tracking**
   - System maintains migration history in database
   - Prevents duplicate execution
   - Tracks applied migrations per bucket/ledger

3. **Auto-Upgrade Option**
   ```go
   cmd.Flags().Bool(AutoUpgradeFlag, false, "Automatically upgrade all schemas")
   ```
   - When enabled, migrations run automatically on server startup
   - Controlled via `--auto-upgrade` flag or env var

4. **Ledger-Specific Schemas**
   - Each ledger uses its own PostgreSQL schema
   - Named: `{{ledger-name}}`
   - Migrations run per-ledger

### Storage Module Configuration
**Location**: `/home/user/ledger/cmd/serve.go` (lines 98-100)

```go
storage.NewFXModule(storage.ModuleConfig{
    AutoUpgrade: cfg.AutoUpgrade,
}),
```

### Schema Structure
**System Schema** (`_system`):
- Ledger metadata table
- User metadata
- Exporter/pipeline configurations

**Per-Ledger Schema** (`{ledger-name}`):
- transactions table
- accounts table
- accounts_volumes table
- moves (postings) table
- logs (audit trail) table
- Various indexes

---

## 7. Testing Structure

### Test Organization
**Location**: `/home/user/ledger/test/`

```
test/
├── e2e/                          # End-to-end integration tests
│   ├── api_accounts_list_test.go
│   ├── api_transactions_create_test.go
│   ├── api_auth_test.go
│   └── ... (20+ test files)
├── migrations/
│   └── upgrade_test.go
├── performance/
│   ├── pkg/
│   │   ├── read/
│   │   │   └── read_test.go
│   │   └── write/
│   │       └── write_test.go
│   └── env/                      # Test environment setup
└── stress/
```

### Unit Tests
**Pattern**: `*_test.go` colocated with implementation

**Example**: `/home/user/ledger/internal/api/v1/controllers_transactions_create_test.go`

```go
package v1

import (
    "testing"
    "github.com/stretchr/testify/assert"
)

func TestCreateTransaction(t *testing.T) {
    // Arrange
    // Act
    // Assert
}
```

### Integration Tests (E2E)
**Tool**: Ginkgo v2 + Gomega

**Build Tag**: `//go:build it` (integration tests)

**Example**: `/home/user/ledger/test/e2e/api_auth_test.go`

```go
//go:build it

package test_suite

import (
    . "github.com/onsi/ginkgo/v2"
    . "github.com/onsi/gomega"
)

var _ = Context("Ledger authentication API tests", func() {
    var (
        db = UseTemplatedDatabase()
        ctx = logging.TestingContext()
    )
    
    testServer := ginkgo.DeferTestServer(...)
    
    BeforeEach(func(specContext SpecContext) {
        // Test setup
    })
    
    Context("when listing transactions", func() {
        It("should return transactions", func() {
            // Test implementation
        })
    })
})
```

### Test Server
**Location**: `/home/user/ledger/pkg/testserver/`

Provides fixtures for:
- Database setup (PostgreSQL via Docker)
- Test server instance
- Authentication (OIDC mock)
- Client creation

### Running Tests

```bash
# Unit tests
go test ./...

# Integration tests (requires docker)
go test -tags=it ./test/e2e/...

# Performance tests
go test ./test/performance/pkg/write/...
```

---

## 8. Existing API Endpoint Patterns

### Endpoint Naming Conventions

#### Path Patterns
```
GET    /{ledger}/_info                          # Info
GET    /{ledger}/stats                          # Stats
GET    /{ledger}/logs                           # Audit logs

GET    /{ledger}/accounts                       # List accounts
HEAD   /{ledger}/accounts                       # Count accounts
GET    /{ledger}/accounts/{address}             # Get account
POST   /{ledger}/accounts/{address}/metadata    # Add metadata
DELETE /{ledger}/accounts/{address}/metadata/{key}  # Delete metadata

GET    /{ledger}/transactions                   # List transactions
HEAD   /{ledger}/transactions                   # Count transactions
POST   /{ledger}/transactions                   # Create transaction
GET    /{ledger}/transactions/{id}              # Get transaction
POST   /{ledger}/transactions/{id}/revert       # Revert transaction
POST   /{ledger}/transactions/{id}/metadata     # Add metadata
DELETE /{ledger}/transactions/{id}/metadata/{key}  # Delete metadata

GET    /{ledger}/balances                       # List volumes/balances
GET    /{ledger}/aggregate/balances             # Aggregate balances
```

### Standard Response Format

**Success Response**:
```json
{
    "data": { /* response data */ }
}
```

**Error Response**:
```json
{
    "error": "ERROR_CODE",
    "message": "Human readable message",
    "details": "Optional stack trace in debug mode"
}
```

### Common Query Parameters

1. **Pagination**
   ```
   ?pageSize=10&after=cursor
   ```
   - Configurable via `--max-page-size` (default 100)
   - Default page size configurable via `--default-page-size` (default 15)

2. **Filtering**
   ```
   ?address=users:.+              # Regex pattern
   ?metadata[key]=value           # Metadata key-value pairs
   ?metadata[a.nested.key]=value  # Nested metadata
   ```

3. **Expansion**
   ```
   ?expand=metadata,volumes       # Include additional fields
   ```

4. **Sorting**
   ```
   ?sort=timestamp&order=asc|desc
   ```

5. **Preview (Dry-run)**
   ```
   ?preview=true                  # Execute without persisting
   ```

### Common Headers

- `Idempotency-Key: {uuid}` - Idempotent request handling
- `X-Request-ID: {uuid}` - Request tracking (auto-generated)
- `Authorization: Bearer {token}` - OAuth2/JWT token

### HTTP Status Codes Used

| Code | Usage |
|------|-------|
| 200 | Success |
| 204 | No content (HEAD requests, successful deletes) |
| 400 | Validation error, insufficient funds, conflicts |
| 401 | Unauthorized (auth required) |
| 403 | Forbidden (insufficient permissions) |
| 404 | Not found (ledger, transaction, etc.) |
| 409 | Conflict (duplicate reference, idempotency key) |
| 422 | Unprocessable entity (invalid input) |
| 503 | Service unavailable (too many clients) |
| 500 | Internal server error |

### Request Body Patterns

#### Create Transaction
```json
{
    "postings": [
        {
            "amount": 100,
            "asset": "USD",
            "source": "world",
            "destination": "alice"
        }
    ],
    "metadata": {
        "order_id": "123"
    },
    "timestamp": "2024-01-01T00:00:00Z",
    "reference": "order:123"
}
```

Or with NumScript:
```json
{
    "script": {
        "plain": "send [USD 100] from world to alice"
    },
    "metadata": {...},
    "reference": "order:123"
}
```

#### Add Metadata
```json
{
    "metadata": {
        "custom_field": "value",
        "nested": {
            "field": "value"
        }
    }
}
```

### API Versions

**V1** (`/{ledger}/...`):
- Legacy endpoints
- Auto-creates ledger if not exists
- Direct path mapping

**V2** (`/v2/{ledger}/...`):
- Enhanced structure
- Explicit ledger management
- Better bulk support
- Pipeline/exporter management
- Consistent nested routing

### Handler Function Signature
```go
func handlerName(w http.ResponseWriter, r *http.Request) {
    // 1. Extract ledger from context
    l := common.LedgerFromContext(r.Context())
    
    // 2. Parse request
    var payload RequestType
    if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
        api.BadRequest(w, ErrorCode, err)
        return
    }
    
    // 3. Call controller
    result, err := l.SomeOperation(r.Context(), getCommandParameters(r, ...))
    
    // 4. Handle errors
    if err != nil {
        switch {
        case errors.Is(err, specificError):
            api.BadRequest(w, CODE, err)
        default:
            common.HandleCommonErrors(w, r, err)
        }
        return
    }
    
    // 5. Return response
    api.Ok(w, result)
}
```

---

## Implementation Checklist for ILE Platform Integration

When implementing custom ILE Platform integration endpoints, follow these patterns:

1. **Route Definition**
   - Add to `/internal/api/v2/routes.go`
   - Place within appropriate chi.Router group
   - Use standard HTTP methods and paths

2. **Handler Implementation**
   - Create new file: `/internal/api/v2/controllers_ile_*.go`
   - Extract ledger: `l := common.LedgerFromContext(r.Context())`
   - Use `getCommandParameters(r, input)` for idempotency
   - Follow error handling patterns from `common/errors.go`

3. **Request/Response Types**
   - Define in same file or separate `v2/requests.go`
   - Use JSON struct tags with proper types
   - Document with comments for OpenAPI generation

4. **Testing**
   - Add test in `/test/e2e/api_ile_*_test.go`
   - Use test server fixtures
   - Test happy path, errors, auth

5. **Documentation**
   - Update `/openapi.yaml`
   - Add operation tags: `ile`
   - Document required scopes in security

6. **Configuration**
   - Add flags to command if needed
   - Use Viper for env var support
   - Document in CONTRIBUTING.md

---

## Key Dependencies Summary

```
github.com/go-chi/chi/v5              v5.2.3      # HTTP routing
github.com/uptrace/bun                v1.2.15     # ORM
github.com/formancehq/go-libs/v3      (latest)    # Common utilities
go.uber.org/fx                        v1.24.0     # Dependency injection
github.com/onsi/ginkgo/v2             v2.23.4     # Testing framework
go.opentelemetry.io/otel              v1.38.0     # Observability
```

---

## Quick Reference: Key Files to Understand First

1. `/home/user/ledger/cmd/serve.go` - Server setup & dependency injection
2. `/home/user/ledger/internal/api/router.go` - Main router factory
3. `/home/user/ledger/internal/api/v2/routes.go` - Current API routes
4. `/home/user/ledger/internal/controller/system/controller.go` - System logic
5. `/home/user/ledger/internal/controller/ledger/controller.go` - Ledger logic
6. `/home/user/ledger/internal/api/common/middleware_resolver.go` - Ledger middleware
7. `/home/user/ledger/internal/api/common/errors.go` - Error handling
8. `/home/user/ledger/internal/api/v2/controllers_*.go` - Endpoint implementations

---

*Report generated from codebase exploration*
