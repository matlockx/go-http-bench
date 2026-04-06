# go-http-bench

Benchmark suite comparing Go HTTP frameworks and routers for JSON API performance.

## Results

> Tested on Apple M4 Max · Go 1.26.1 · darwin/arm64 · 5 runs averaged (benchstat)
>
> Historical results and version diffs: [`results/`](./results/)

### GET /small/{id} — ~100 bytes JSON response (lower is better)

```mermaid
%%{init: {'theme': 'base', 'themeVariables': {'xyChart': {'plotColorPalette': '#2563EB'}}}}%%
xychart-beta
    x-axis ["fiber", "hertz", "httpr", "echo", "gin", "stdlib", "chi", "gorilla", "huma-std", "huma-chi"]
    y-axis "ns/op" 0 --> 2500
    bar [488, 1222, 1398, 1431, 1444, 1464, 1661, 1827, 1914, 2155]
```

| Rank | Framework | ns/op | B/op | allocs/op | vs stdlib |
|:----:|-----------|------:|-----:|----------:|:---------:|
| 🥇 | **fiber** | 488 | 1,707 | 9 | 3.00× faster |
| 🥈 | **hertz** | 1,222 | 3,959 | 31 | 1.20× faster |
| 🥉 | **httprouter** | 1,398 | 6,209 | 20 | 1.05× faster |
| 4 | echo | 1,431 | 6,232 | 20 | ~same |
| 5 | gin | 1,444 | 6,248 | 20 | ~same |
| 6 | **stdlib** | 1,464 | 6,193 | 20 | — |
| 7 | chi | 1,661 | 6,890 | 23 | 1.13× slower |
| 8 | gorilla | 1,827 | 7,339 | 27 | 1.25× slower |
| 9 | huma-stdlib | 1,914 | 6,511 | 27 | 1.31× slower |
| 10 | huma-chi | 2,155 | 7,210 | 30 | 1.47× slower |

### GET /medium/{id} — ~1KB JSON response (lower is better)

```mermaid
%%{init: {'theme': 'base', 'themeVariables': {'xyChart': {'plotColorPalette': '#2563EB'}}}}%%
xychart-beta
    x-axis ["fiber", "httpr", "stdlib", "echo", "gin", "chi", "gorilla", "hertz", "huma-std", "huma-chi"]
    y-axis "ns/op" 0 --> 4000
    bar [1457, 2378, 2423, 2486, 2546, 2671, 2815, 3016, 3051, 3281]
```

| Rank | Framework | ns/op | B/op | allocs/op | vs stdlib |
|:----:|-----------|------:|-----:|----------:|:---------:|
| 🥇 | **fiber** | 1,457 | 2,903 | 12 | 1.66× faster |
| 🥈 | **httprouter** | 2,378 | 7,385 | 23 | 1.02× faster |
| 🥉 | **stdlib** | 2,423 | 7,369 | 23 | — |
| 4 | echo | 2,486 | 7,409 | 23 | 1.03× slower |
| 5 | gin | 2,546 | 8,068 | 23 | 1.05× slower |
| 6 | chi | 2,671 | 8,067 | 26 | 1.10× slower |
| 7 | gorilla | 2,815 | 8,517 | 30 | 1.16× slower |
| 8 | hertz | 3,016 | 6,579 | 35 | 1.24× slower |
| 9 | huma-stdlib | 3,051 | 7,839 | 30 | 1.26× slower |
| 10 | huma-chi | 3,281 | 8,541 | 33 | 1.35× slower |

### POST /small — ~100 bytes JSON decode → encode (lower is better)

```mermaid
%%{init: {'theme': 'base', 'themeVariables': {'xyChart': {'plotColorPalette': '#2563EB'}}}}%%
xychart-beta
    x-axis ["fiber", "hertz", "stdlib", "httpr", "echo", "gin", "chi", "gorilla", "huma-std", "huma-chi"]
    y-axis "ns/op" 0 --> 4000
    bar [1068, 1945, 2217, 2249, 2322, 2331, 2347, 2539, 3488, 3691]
```

| Rank | Framework | ns/op | B/op | allocs/op | vs stdlib |
|:----:|-----------|------:|-----:|----------:|:---------:|
| 🥇 | **fiber** | 1,068 | 2,102 | 19 | 2.08× faster |
| 🥈 | **hertz** | 1,945 | 7,505 | 52 | 1.14× faster |
| 🥉 | **stdlib** | 2,217 | 7,541 | 31 | — |
| 4 | httprouter | 2,249 | 7,541 | 31 | ~same |
| 5 | echo | 2,322 | 7,597 | 32 | 1.05× slower |
| 6 | gin | 2,331 | 7,622 | 32 | 1.05× slower |
| 7 | chi | 2,347 | 7,918 | 33 | 1.06× slower |
| 8 | gorilla | 2,539 | 8,399 | 38 | 1.15× slower |
| 9 | huma-stdlib | 3,488 | 7,757 | 48 | 1.57× slower |
| 10 | huma-chi | 3,691 | 8,136 | 50 | 1.66× slower |

### POST /medium — ~1KB JSON decode → encode (lower is better)

```mermaid
%%{init: {'theme': 'base', 'themeVariables': {'xyChart': {'plotColorPalette': '#2563EB'}}}}%%
xychart-beta
    x-axis ["hertz", "fiber", "httpr", "stdlib", "echo", "chi", "gin", "gorilla", "huma-std", "huma-chi"]
    y-axis "ns/op" 0 --> 16000
    bar [5256, 6478, 8059, 8167, 8171, 8370, 8393, 8566, 15576, 15635]
```

| Rank | Framework | ns/op | B/op | allocs/op | vs stdlib |
|:----:|-----------|------:|-----:|----------:|:---------:|
| 🥇 | **hertz** | 5,256 | 14,989 | 84 | 1.55× faster |
| 🥈 | **fiber** | 6,478 | 4,918 | 57 | 1.26× faster |
| 🥉 | **httprouter** | 8,059 | 11,318 | 72 | 1.01× faster |
| 4 | **stdlib** | 8,167 | 11,318 | 72 | — |
| 5 | echo | 8,171 | 11,378 | 73 | ~same |
| 6 | chi | 8,370 | 11,700 | 74 | 1.02× slower |
| 7 | gin | 8,393 | 12,056 | 73 | 1.03× slower |
| 8 | gorilla | 8,566 | 12,183 | 79 | 1.05× slower |
| 9 | huma-stdlib | 15,576 | 13,442 | 198 | 1.91× slower |
| 10 | huma-chi | 15,635 | 13,828 | 200 | 1.91× slower |

### Allocations comparison

```mermaid
%%{init: {'theme': 'base', 'themeVariables': {'xyChart': {'plotColorPalette': '#2563EB'}}}}%%
xychart-beta
    x-axis ["fiber", "httpr", "stdlib", "echo", "gin", "chi", "gorilla", "hertz", "huma-std", "huma-chi"]
    y-axis "allocs/op" 0 --> 210
    bar [57, 72, 72, 73, 73, 74, 79, 84, 198, 200]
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

- **Hertz excels at JSON-heavy workloads** by using ByteDance's Sonic JSON encoder. For POST Medium (the most JSON-intensive benchmark), Hertz is 1.55× faster than stdlib. The trade-off: higher allocation counts (84 allocs vs 72) and a smaller Western community. Note: Hertz's POST Small regressed ~8% vs Go 1.25.0 (likely a Netpoll/Sonic version bump side-effect).

- **stdlib is the new baseline.** Since Go 1.22's enhanced `ServeMux` routing, the standard library matches or beats most third-party routers. There's less reason than ever to reach for a third-party router on performance grounds alone.

- **Echo and Gin add convenience for free.** Both frameworks are within 1–5% of stdlib performance while providing ergonomic JSON binding (`c.JSON()`, `c.Bind()`). The performance difference is negligible for any real-world application.

- **Huma's abstraction has a measurable cost.** Typed operations with automatic parameter binding and OpenAPI generation add ~90% overhead. Worth it if you value type safety and auto-generated API documentation; not worth it if raw throughput matters.

- **Allocations are dominated by JSON encoding**, not routing. All net/http-based frameworks show nearly identical allocs/op for the same payload size, confirming that `encoding/json` is the bottleneck — not the router. Fiber achieves fewer allocations through fasthttp's buffer pooling.

- **Go 1.26.1 is universally faster.** Across all frameworks, Go 1.26.1 delivers a **~6.5% geomean improvement** in ns/op vs Go 1.25.0, with zero change in allocation counts. The largest gains are in GET workloads (8–14%), driven by runtime and compiler improvements.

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
# Run all benchmarks (5 runs, 1s per test)
make bench

# Run benchmarks and archive under results/<go-version>/
make bench-save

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
├── go.mod                      # Module definition (Go 1.26)
├── go.sum                      # Dependency checksums
├── Makefile                    # Benchmark targets
├── README.md                   # This file (always reflects latest run)
├── docs/
│   └── architecture/
│       └── adr/                # Architecture Decision Records
│           ├── TEMPLATE.md     # ADR template
│           ├── ADR-001-...     # Benchmark suite architecture
│           ├── ADR-002-...     # Native handler benchmarking
│           └── ADR-003-...     # Results archiving convention
├── results/                    # Historical benchmark results (committed)
│   ├── CHANGELOG.md            # benchstat diffs across Go versions
│   ├── go1.25.0/               # Go 1.25.0 run
│   │   ├── run.txt             # Raw benchstat output
│   │   └── README.md           # Results tables for that version
│   └── go1.26.1/               # Go 1.26.1 run
│       ├── run.txt             # Raw benchstat output
│       └── README.md           # Results tables for that version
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
│   └── results/                # Transient benchmark output (gitignored)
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

- Go 1.26+ (required by `huma/v2`)
- Optional: `benchstat` for statistical comparison (`go install golang.org/x/perf/cmd/benchstat@latest`)

## Version History

| Go Version | geomean ns/op | Notes |
|------------|:-------------:|-------|
| [1.25.0](./results/go1.25.0/README.md) | 3,125 ns | Baseline run |
| [1.26.1](./results/go1.26.1/README.md) | 2,920 ns | **−6.5%** across all frameworks |

See [`results/CHANGELOG.md`](./results/CHANGELOG.md) for full benchstat diff.
