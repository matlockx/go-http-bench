# go-http-bench

Benchmark suite comparing Go HTTP frameworks and routers for JSON API performance.

## Results

> Tested on Apple M4 Max · Go 1.25.0 · darwin/arm64 · 3 runs averaged

### GET /small/{id} — ~100 bytes JSON response (lower is better)

```mermaid
%%{init: {'theme': 'base', 'themeVariables': {'xyChart': {'plotColorPalette': '#2563EB'}}}}%%
xychart-beta
    title "GET Small — ns/op (lower is better)"
    x-axis ["fiber", "hertz", "httprouter", "gin", "stdlib", "echo", "chi", "gorilla", "huma-stdlib", "huma-chi"]
    y-axis "Nanoseconds per operation" 0 --> 2500
    bar [525, 1319, 1585, 1638, 1644, 1650, 1904, 2039, 2162, 2382]
```

| Rank | Framework | ns/op | B/op | allocs/op | vs stdlib |
|:----:|-----------|------:|-----:|----------:|:---------:|
| 🥇 | **fiber** | 525 | 1,708 | 9 | 3.13× faster |
| 🥈 | **hertz** | 1,319 | 4,088 | 31 | 1.25× faster |
| 🥉 | **httprouter** | 1,585 | 6,213 | 20 | 1.04× faster |
| 4 | gin | 1,638 | 6,254 | 20 | ~same |
| 5 | **stdlib** | 1,644 | 6,197 | 20 | — |
| 6 | echo | 1,650 | 6,238 | 20 | ~same |
| 7 | chi | 1,904 | 6,897 | 23 | 1.16× slower |
| 8 | gorilla | 2,039 | 7,345 | 27 | 1.24× slower |
| 9 | huma-stdlib | 2,162 | 6,519 | 27 | 1.31× slower |
| 10 | huma-chi | 2,382 | 7,219 | 30 | 1.45× slower |

### GET /medium/{id} — ~1KB JSON response (lower is better)

```mermaid
%%{init: {'theme': 'base', 'themeVariables': {'xyChart': {'plotColorPalette': '#2563EB'}}}}%%
xychart-beta
    title "GET Medium — ns/op (lower is better)"
    x-axis ["fiber", "httprouter", "echo", "stdlib", "gin", "chi", "hertz", "gorilla", "huma-stdlib", "huma-chi"]
    y-axis "Nanoseconds per operation" 0 --> 4000
    bar [1606, 2776, 2796, 2844, 2885, 3062, 3235, 3252, 3489, 3700]
```

| Rank | Framework | ns/op | B/op | allocs/op | vs stdlib |
|:----:|-----------|------:|-----:|----------:|:---------:|
| 🥇 | **fiber** | 1,606 | 2,904 | 12 | 1.77× faster |
| 🥈 | **httprouter** | 2,776 | 7,391 | 23 | 1.02× faster |
| 🥉 | **echo** | 2,796 | 7,417 | 23 | 1.02× faster |
| 4 | **stdlib** | 2,844 | 7,375 | 23 | — |
| 5 | gin | 2,885 | 8,077 | 23 | 1.01× slower |
| 6 | chi | 3,062 | 8,077 | 26 | 1.08× slower |
| 7 | hertz | 3,235 | 6,741 | 35 | 1.14× slower |
| 8 | gorilla | 3,252 | 8,527 | 30 | 1.14× slower |
| 9 | huma-stdlib | 3,489 | 7,849 | 30 | 1.23× slower |
| 10 | huma-chi | 3,700 | 8,553 | 33 | 1.30× slower |

### POST /small — ~100 bytes JSON decode → encode (lower is better)

```mermaid
%%{init: {'theme': 'base', 'themeVariables': {'xyChart': {'plotColorPalette': '#2563EB'}}}}%%
xychart-beta
    title "POST Small — ns/op (lower is better)"
    x-axis ["fiber", "hertz", "httprouter", "stdlib", "echo", "gin", "chi", "gorilla", "huma-stdlib", "huma-chi"]
    y-axis "Nanoseconds per operation" 0 --> 4000
    bar [1102, 1796, 2345, 2421, 2480, 2531, 2555, 2719, 3692, 3789]
```

| Rank | Framework | ns/op | B/op | allocs/op | vs stdlib |
|:----:|-----------|------:|-----:|----------:|:---------:|
| 🥇 | **fiber** | 1,102 | 2,103 | 19 | 2.20× faster |
| 🥈 | **hertz** | 1,796 | 6,876 | 52 | 1.35× faster |
| 🥉 | **httprouter** | 2,345 | 7,544 | 31 | 1.03× faster |
| 4 | **stdlib** | 2,421 | 7,544 | 31 | — |
| 5 | echo | 2,480 | 7,602 | 32 | 1.02× slower |
| 6 | gin | 2,531 | 7,630 | 32 | 1.05× slower |
| 7 | chi | 2,555 | 7,923 | 33 | 1.06× slower |
| 8 | gorilla | 2,719 | 8,404 | 38 | 1.12× slower |
| 9 | huma-stdlib | 3,692 | 7,763 | 48 | 1.53× slower |
| 10 | huma-chi | 3,789 | 8,143 | 50 | 1.56× slower |

### POST /medium — ~1KB JSON decode → encode (lower is better)

```mermaid
%%{init: {'theme': 'base', 'themeVariables': {'xyChart': {'plotColorPalette': '#2563EB'}}}}%%
xychart-beta
    title "POST Medium — ns/op (lower is better)"
    x-axis ["hertz", "fiber", "httprouter", "echo", "stdlib", "chi", "gin", "gorilla", "huma-stdlib", "huma-chi"]
    y-axis "Nanoseconds per operation" 0 --> 16000
    bar [5243, 6624, 8301, 8414, 8433, 8510, 8660, 8758, 15654, 15741]
```

| Rank | Framework | ns/op | B/op | allocs/op | vs stdlib |
|:----:|-----------|------:|-----:|----------:|:---------:|
| 🥇 | **hertz** | 5,243 | 13,979 | 83 | 1.61× faster |
| 🥈 | **fiber** | 6,624 | 4,919 | 57 | 1.27× faster |
| 🥉 | **httprouter** | 8,301 | 11,320 | 72 | 1.02× faster |
| 4 | echo | 8,414 | 11,384 | 73 | ~same |
| 5 | **stdlib** | 8,433 | 11,321 | 72 | — |
| 6 | chi | 8,510 | 11,705 | 74 | 1.01× slower |
| 7 | gin | 8,660 | 12,063 | 73 | 1.03× slower |
| 8 | gorilla | 8,758 | 12,187 | 79 | 1.04× slower |
| 9 | huma-stdlib | 15,654 | 13,445 | 198 | 1.86× slower |
| 10 | huma-chi | 15,741 | 13,831 | 200 | 1.87× slower |

### Allocations comparison

```mermaid
%%{init: {'theme': 'base', 'themeVariables': {'xyChart': {'plotColorPalette': '#2563EB'}}}}%%
xychart-beta
    title "Allocations per operation — POST Medium (lower is better)"
    x-axis ["fiber", "httprouter", "stdlib", "echo", "gin", "chi", "gorilla", "hertz", "huma-stdlib", "huma-chi"]
    y-axis "allocs/op" 0 --> 210
    bar [57, 72, 72, 73, 73, 74, 79, 83, 198, 200]
```

## Analysis

### Speed tiers

The frameworks fall into three distinct performance tiers:

| Tier | Frameworks | POST Medium ns/op | Characteristics |
|------|-----------|------------------:|-----------------|
| 🟢 **Fast** | fiber, hertz | 5,200–6,600 | Custom JSON (Sonic) or fasthttp zero-copy I/O |
| 🔵 **Baseline** | stdlib, httprouter, echo, gin, chi, gorilla | 8,300–8,800 | All within ~5% of each other |
| 🟡 **Overhead** | huma-stdlib, huma-chi | ~15,700 | Typed operations + reflection cost |

### Key insights

- **Fiber is the fastest for GET and small POST** — fasthttp's zero-copy design and pooled allocations make it 2–3× faster than stdlib for read-heavy workloads. Only 9 allocs/op for GET Small vs 20 for net/http-based routers. For larger POST payloads, Hertz's Sonic JSON encoder gives it the edge.

- **Hertz excels at JSON-heavy workloads** by using ByteDance's Sonic JSON encoder. For POST Medium (the most JSON-intensive benchmark), Hertz is 1.6× faster than stdlib. The trade-off: higher allocation counts (83 allocs vs 72) and a smaller Western community.

- **stdlib is the new baseline.** Since Go 1.22's enhanced `ServeMux` routing, the standard library matches or beats most third-party routers. There's less reason than ever to reach for a third-party router on performance grounds alone.

- **Echo and Gin add convenience for free.** Both frameworks are within 1–5% of stdlib performance while providing ergonomic JSON binding (`c.JSON()`, `c.Bind()`). The performance difference is negligible for any real-world application.

- **Huma's abstraction has a measurable cost.** Typed operations with automatic parameter binding and OpenAPI generation add ~85% overhead. Worth it if you value type safety and auto-generated API documentation; not worth it if raw throughput matters.

- **Allocations are dominated by JSON encoding**, not routing. All net/http-based frameworks show nearly identical allocs/op for the same payload size, confirming that `encoding/json` is the bottleneck — not the router. Fiber achieves fewer allocations through fasthttp's buffer pooling.

### Choosing a framework

| If you need... | Use | Why |
|----------------|-----|-----|
| Maximum GET speed | **fiber** | Fastest GET by 2–3×, fasthttp zero-copy |
| Maximum JSON throughput | **hertz** | Sonic JSON, fastest POST Medium |
| Zero dependencies | **stdlib** | Competitive since Go 1.22, no deps |
| Ergonomic API + speed | **echo** or **gin** | <3% overhead, clean JSON handling |
| Lightweight router | **httprouter** or **chi** | httprouter is fastest, chi adds middleware |
| OpenAPI-first design | **huma** | Typed ops, auto docs, accept the ~85% overhead |
| Express.js familiarity | **fiber** | Great DX + fastest GET performance |

---

## Frameworks Tested

### Simple Routers (manual JSON encoding/decoding)

| Router | Import Path | Handler Signature |
|--------|-------------|-------------------|
| **net/http (stdlib)** | `net/http` | `func(w http.ResponseWriter, r *http.Request)` |
| **Chi** | `github.com/go-chi/chi/v5` | `func(w http.ResponseWriter, r *http.Request)` |
| **Gorilla Mux** | `github.com/gorilla/mux` | `func(w http.ResponseWriter, r *http.Request)` |
| **HttpRouter** | `github.com/julienschmidt/httprouter` | `func(w http.ResponseWriter, r *http.Request, ps httprouter.Params)` |

### Frameworks (built-in JSON binding)

| Framework | Import Path | Handler Signature |
|-----------|-------------|-------------------|
| **Echo** | `github.com/labstack/echo/v4` | `func(c echo.Context) error` |
| **Gin** | `github.com/gin-gonic/gin` | `func(c *gin.Context)` |
| **Fiber** | `github.com/gofiber/fiber/v2` | `func(c *fiber.Ctx) error` |
| **Hertz** | `github.com/cloudwego/hertz` | `func(ctx context.Context, c *app.RequestContext)` |
| **Huma (Chi)** | `github.com/danielgtaylor/huma/v2` | `func(ctx context.Context, input *I) (*O, error)` |
| **Huma (stdlib)** | `github.com/danielgtaylor/huma/v2` | `func(ctx context.Context, input *I) (*O, error)` |

> **Note:** Fiber uses `fasthttp` (not `net/http`) and Hertz uses ByteDance's Netpoll.
> Fiber is benchmarked via direct `fasthttp.RequestCtx` + `app.Handler()` calls (matching
> Fiber's own benchmark approach); Hertz uses `ut.PerformRequest`.
>
> **⚠️ Cross-category caveat:** Simple routers are benchmarked through `httptest.NewRecorder` (net/http),
> while Fiber uses direct fasthttp handler invocation and Hertz uses `ut.PerformRequest`.
> The test harness overhead differs between these approaches, so comparing absolute numbers
> across categories (e.g. stdlib vs Fiber) should be done with caution. Within-category
> comparisons are directly meaningful.

## Benchmark Scenarios

Each framework is tested across **4 scenarios**:

| Scenario | Method | Payload | Description |
|----------|--------|---------|-------------|
| `GET_Small` | GET | ~100B | Return a flat JSON struct |
| `GET_Medium` | GET | ~1KB | Return a nested JSON struct with arrays |
| `POST_Small` | POST | ~100B | Decode + re-encode a flat JSON struct |
| `POST_Medium` | POST | ~1KB | Decode + re-encode a nested JSON struct |

## Quick Start

```bash
# Run all benchmarks (1s per test)
make bench

# Quick smoke test (100ms per test)
make bench-short

# Run only GET or POST benchmarks
make bench-get
make bench-post

# Filter by category
make bench-routers      # stdlib, chi, gorilla, httprouter
make bench-frameworks   # echo, gin, fiber, hertz, huma

# Statistical comparison (5 runs + benchstat)
make compare
```

## Methodology

- **Harness:** Go's `testing.B` with `b.ReportAllocs()` and `b.Loop()` (Go 1.24+)
- **No network:** Uses `httptest.NewRequest` + `httptest.NewRecorder` for `net/http`-based frameworks; direct `fasthttp.RequestCtx` handler calls for Fiber; `ut.PerformRequest` for Hertz
- **No middleware:** All frameworks run without logging, recovery, or other middleware
- **Pre-marshaled payloads:** POST request bodies are pre-marshaled; the benchmark measures decode → encode round-trip
- **Fair comparison:** Each handler does identical logical work (parse params, decode JSON, encode JSON response)

### Metrics

| Metric | Description |
|--------|-------------|
| `ns/op` | Nanoseconds per operation (lower is better) |
| `B/op` | Bytes allocated per operation (lower is better) |
| `allocs/op` | Number of heap allocations per operation (lower is better) |

## Project Structure

```
go-http-bench/
├── go.mod                      # Module definition (Go 1.25)
├── go.sum                      # Dependency checksums
├── Makefile                    # Benchmark targets
├── README.md                   # This file
├── payload/
│   └── payload.go              # Shared JSON types + test data
├── router/
│   ├── router.go               # Common Framework interface + registry
│   ├── stdlib.go               # net/http adapter
│   ├── chi.go                  # Chi adapter
│   ├── gorilla.go              # Gorilla Mux adapter
│   ├── httprouter.go           # HttpRouter adapter
│   ├── echo.go                 # Echo adapter
│   ├── gin.go                  # Gin adapter
│   ├── fiber.go                # Fiber adapter (fasthttp handler direct call)
│   ├── hertz.go                # Hertz adapter (native test API)
│   ├── huma_chi.go             # Huma with Chi backend
│   ├── huma_stdlib.go          # Huma with stdlib backend
│   └── router_test.go          # Correctness tests for all adapters
├── bench/
│   ├── bench_test.go           # Benchmark functions
│   ├── helpers.go              # Request builders + test utilities
│   └── results/                # Saved benchmark output (gitignored)
└── AGENTS.md                   # AI assistant context
```

## JSON Payloads

### Small (~100 bytes)

```json
{
  "id": 1,
  "name": "Jane Doe",
  "email": "jane@example.com"
}
```

### Medium (~1KB)

```json
{
  "id": 1,
  "name": "Jane Doe",
  "email": "jane@example.com",
  "bio": "Software engineer with 10 years of experience...",
  "active": true,
  "age": 32,
  "addresses": [
    {"street": "123 Main St", "city": "San Francisco", "state": "CA", "zip_code": "94102", "country": "US"},
    {"street": "456 Oak Ave", "city": "Portland", "state": "OR", "zip_code": "97201", "country": "US"},
    {"street": "789 Pine Rd", "city": "Seattle", "state": "WA", "zip_code": "98101", "country": "US"}
  ],
  "tags": ["golang", "distributed-systems", "kubernetes", "docker", "postgresql", "kafka", "grpc", "rest-api"],
  "scores": [98.5, 87.3, 95.1, 72.8, 91.0, 88.6, 76.4, 93.2]
}
```

## Correctness Tests

Before trusting benchmark numbers, verify all adapters return correct responses:

```bash
# Run correctness tests for all frameworks
go test -v ./router/

# Or via make
make test
```

Tests verify:
- HTTP 200 status for all GET/POST routes
- Valid JSON response bodies
- Round-trip fidelity (POST input matches response)
- Registry integrity (categories, native vs http.Handler)

## Adding a Framework

1. Create `router/<name>.go`
2. Implement the routes (GET/POST for small/medium payloads)
3. Register via `init()` calling `router.Register()`
4. Run `make bench` — the new framework appears automatically

## Requirements

- Go 1.25+ (required by `huma/v2`)
- Optional: `benchstat` for statistical comparison (`go install golang.org/x/perf/cmd/benchstat@latest`)
