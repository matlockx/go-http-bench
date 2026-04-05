# go-http-bench

Benchmark suite comparing Go HTTP frameworks and routers for JSON API performance.

## Results

> Tested on Apple M4 Max · Go 1.25.0 · darwin/arm64 · 3 runs averaged

### GET /small/{id} — ~100 bytes JSON response (lower is better)

```mermaid
%%{init: {'theme': 'base', 'themeVariables': {'primaryColor': '#4CAF50'}}}%%
xychart-beta
    title "GET Small — ns/op (lower is better)"
    x-axis ["hertz", "httprouter", "echo", "stdlib", "gin", "chi", "gorilla", "huma-stdlib", "huma-chi", "fiber"]
    y-axis "Nanoseconds per operation" 0 --> 5000
    bar [1295, 1609, 1636, 1668, 1672, 1893, 2089, 2196, 2428, 4529]
```

| Rank | Framework | ns/op | B/op | allocs/op | vs stdlib |
|:----:|-----------|------:|-----:|----------:|:---------:|
| 🥇 | **hertz** | 1,295 | 4,087 | 31 | 1.29× faster |
| 🥈 | **httprouter** | 1,609 | 6,212 | 20 | 1.04× faster |
| 🥉 | **echo** | 1,636 | 6,238 | 20 | 1.02× faster |
| 4 | **stdlib** | 1,668 | 6,196 | 20 | — |
| 5 | gin | 1,672 | 6,253 | 20 | ~same |
| 6 | chi | 1,893 | 6,897 | 23 | 1.13× slower |
| 7 | gorilla | 2,089 | 7,344 | 27 | 1.25× slower |
| 8 | huma-stdlib | 2,196 | 6,518 | 27 | 1.32× slower |
| 9 | huma-chi | 2,428 | 7,219 | 30 | 1.46× slower |
| 10 | fiber | 4,529 | 7,238 | 29 | 2.72× slower |

### GET /medium/{id} — ~1KB JSON response (lower is better)

```mermaid
xychart-beta
    title "GET Medium — ns/op (lower is better)"
    x-axis ["httprouter", "echo", "stdlib", "gin", "chi", "hertz", "gorilla", "huma-stdlib", "huma-chi", "fiber"]
    y-axis "Nanoseconds per operation" 0 --> 10000
    bar [2820, 2859, 2884, 2958, 3110, 3245, 3313, 3533, 3794, 8887]
```

| Rank | Framework | ns/op | B/op | allocs/op | vs stdlib |
|:----:|-----------|------:|-----:|----------:|:---------:|
| 🥇 | **httprouter** | 2,820 | 7,392 | 23 | 1.02× faster |
| 🥈 | **echo** | 2,859 | 7,417 | 23 | 1.01× faster |
| 🥉 | **stdlib** | 2,884 | 7,375 | 23 | — |
| 4 | gin | 2,958 | 8,077 | 23 | 1.03× slower |
| 5 | chi | 3,110 | 8,077 | 26 | 1.08× slower |
| 6 | hertz | 3,245 | 6,781 | 35 | 1.13× slower |
| 7 | gorilla | 3,313 | 8,527 | 30 | 1.15× slower |
| 8 | huma-stdlib | 3,533 | 7,850 | 30 | 1.23× slower |
| 9 | huma-chi | 3,794 | 8,553 | 33 | 1.32× slower |
| 10 | fiber | 8,887 | 9,943 | 33 | 3.08× slower |

### POST /small — ~100 bytes JSON decode → encode (lower is better)

```mermaid
xychart-beta
    title "POST Small — ns/op (lower is better)"
    x-axis ["hertz", "httprouter", "stdlib", "echo", "gin", "chi", "gorilla", "huma-stdlib", "huma-chi", "fiber"]
    y-axis "Nanoseconds per operation" 0 --> 9000
    bar [1798, 2410, 2449, 2500, 2585, 2592, 2803, 3722, 3833, 8302]
```

| Rank | Framework | ns/op | B/op | allocs/op | vs stdlib |
|:----:|-----------|------:|-----:|----------:|:---------:|
| 🥇 | **hertz** | 1,798 | 6,856 | 52 | 1.36× faster |
| 🥈 | **httprouter** | 2,410 | 7,543 | 31 | 1.02× faster |
| 🥉 | **stdlib** | 2,449 | 7,543 | 31 | — |
| 4 | echo | 2,500 | 7,601 | 32 | 1.02× slower |
| 5 | gin | 2,585 | 7,629 | 32 | 1.06× slower |
| 6 | chi | 2,592 | 7,922 | 33 | 1.06× slower |
| 7 | gorilla | 2,803 | 8,404 | 38 | 1.14× slower |
| 8 | huma-stdlib | 3,722 | 7,761 | 48 | 1.52× slower |
| 9 | huma-chi | 3,833 | 8,141 | 50 | 1.56× slower |
| 10 | fiber | 8,302 | 9,820 | 48 | 3.39× slower |

### POST /medium — ~1KB JSON decode → encode (lower is better)

```mermaid
xychart-beta
    title "POST Medium — ns/op (lower is better)"
    x-axis ["hertz", "httprouter", "stdlib", "echo", "chi", "gin", "gorilla", "huma-stdlib", "huma-chi", "fiber"]
    y-axis "Nanoseconds per operation" 0 --> 17000
    bar [5247, 8370, 8442, 8525, 8541, 8751, 8784, 15525, 15749, 16223]
```

| Rank | Framework | ns/op | B/op | allocs/op | vs stdlib |
|:----:|-----------|------:|-----:|----------:|:---------:|
| 🥇 | **hertz** | 5,247 | 14,038 | 83 | 1.61× faster |
| 🥈 | **httprouter** | 8,370 | 11,321 | 72 | 1.01× faster |
| 🥉 | **stdlib** | 8,442 | 11,322 | 72 | — |
| 4 | echo | 8,525 | 11,385 | 73 | 1.01× slower |
| 5 | chi | 8,541 | 11,706 | 74 | 1.01× slower |
| 6 | gin | 8,751 | 12,064 | 73 | 1.04× slower |
| 7 | gorilla | 8,784 | 12,188 | 79 | 1.04× slower |
| 8 | huma-stdlib | 15,525 | 13,440 | 198 | 1.84× slower |
| 9 | huma-chi | 15,749 | 13,827 | 200 | 1.87× slower |
| 10 | fiber | 16,223 | 16,800 | 89 | 1.92× slower |

### Allocations comparison

```mermaid
xychart-beta
    title "Allocations per operation — POST Medium (lower is better)"
    x-axis ["httprouter", "stdlib", "echo", "gin", "chi", "gorilla", "hertz", "fiber", "huma-stdlib", "huma-chi"]
    y-axis "allocs/op" 0 --> 210
    bar [72, 72, 73, 73, 74, 79, 83, 89, 198, 200]
```

## Analysis

### Speed tiers

The frameworks fall into four distinct performance tiers:

| Tier | Frameworks | POST Medium ns/op | Characteristics |
|------|-----------|------------------:|-----------------|
| 🟢 **Fast** | hertz | ~5,200 | Custom JSON encoder (Sonic), Netpoll I/O |
| 🔵 **Baseline** | stdlib, httprouter, echo, gin, chi, gorilla | 8,400–8,800 | All within ~5% of each other |
| 🟡 **Overhead** | huma-stdlib, huma-chi | ~15,500 | Typed operations + reflection cost |
| 🔴 **Test penalty** | fiber | ~16,200 | fasthttp↔net/http conversion overhead¹ |

> ¹ Fiber's `app.Test()` converts `*http.Request` → raw HTTP bytes → fasthttp request → response → `*http.Response`. This conversion overhead dominates the benchmark. Real-world Fiber performance (with fasthttp's zero-copy networking) would be significantly better.

### Key insights

- **stdlib is the new baseline.** Since Go 1.22's enhanced `ServeMux` routing, the standard library matches or beats most third-party routers. There's less reason than ever to reach for a third-party router on performance grounds alone.

- **Hertz wins on raw speed** by using ByteDance's Sonic JSON encoder and Netpoll networking. It's 1.3–1.6× faster than stdlib across all benchmarks. The trade-off: higher allocation counts (52–83 allocs vs 20–72) and a smaller Western community.

- **Echo and Gin add convenience for free.** Both frameworks are within 1–5% of stdlib performance while providing ergonomic JSON binding (`c.JSON()`, `c.Bind()`). The performance difference is negligible for any real-world application.

- **Huma's abstraction has a measurable cost.** Typed operations with automatic parameter binding and OpenAPI generation add ~80–90% overhead. Worth it if you value type safety and auto-generated API documentation; not worth it if raw throughput matters.

- **Allocations are dominated by JSON encoding**, not routing. All net/http-based frameworks show nearly identical allocs/op for the same payload size, confirming that `encoding/json` is the bottleneck — not the router.

### Choosing a framework

| If you need... | Use | Why |
|----------------|-----|-----|
| Maximum speed | **hertz** | Fastest in 3/4 benchmarks, Sonic JSON |
| Zero dependencies | **stdlib** | Competitive since Go 1.22, no deps |
| Ergonomic API + speed | **echo** or **gin** | <3% overhead, clean JSON handling |
| Lightweight router | **httprouter** or **chi** | httprouter is fastest, chi adds middleware |
| OpenAPI-first design | **huma** | Typed ops, auto docs, accept the ~85% overhead |
| Express.js familiarity | **fiber** | Great DX, but different networking model |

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
> These are benchmarked via their native test APIs for a fair comparison.
>
> **⚠️ Cross-category caveat:** Simple routers are benchmarked through `httptest.NewRecorder` (net/http),
> while Fiber and Hertz use their respective native test utilities (`app.Test` / `ut.PerformRequest`).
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
- **No network:** Uses `httptest.NewRequest` + `httptest.NewRecorder` for `net/http`-based frameworks; native test APIs for Fiber and Hertz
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
│   ├── helpers.go              # Shared utilities (reusableReader)
│   ├── stdlib.go               # net/http adapter
│   ├── chi.go                  # Chi adapter
│   ├── gorilla.go              # Gorilla Mux adapter
│   ├── httprouter.go           # HttpRouter adapter
│   ├── echo.go                 # Echo adapter
│   ├── gin.go                  # Gin adapter
│   ├── fiber.go                # Fiber adapter (native test API)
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
