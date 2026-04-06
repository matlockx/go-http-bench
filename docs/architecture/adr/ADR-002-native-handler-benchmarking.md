# ADR-002: Native Handler Benchmarking for Non-net/http Frameworks

**Status:** accepted
**Date:** 2026-04-06 (retroactive — original decision in commit `5fb8226`)

## Context

The initial benchmark suite (ADR-001) established a dual-mode interface, but
the first implementation of Fiber benchmarking used `app.Test()` — Fiber's
convenience method that serializes the request to raw HTTP bytes, pipes it
through a goroutine, and parses the response back. This added ~3–5× overhead
that had nothing to do with Fiber's actual routing and serialization performance.

Fiber's own benchmark suite (`fiber/app_test.go`, `Benchmark_Communication_Flow`)
uses direct `fasthttp.RequestCtx` construction + `app.Handler()` calls, bypassing
the HTTP wire format entirely. Similarly, Hertz provides `ut.PerformRequest`
which exercises the engine without starting a network listener.

Hertz (added in the same initial commit `34c4646`) used `ut.PerformRequest`
from the start, following the same principle. But Fiber went through a
false start before landing on direct handler calls.

The question: should we benchmark through the full HTTP serialization path
(consistent but penalizes custom-networking frameworks) or through each
framework's native test API (fair but not directly comparable to net/http
frameworks)?

## Decision

Benchmark Fiber and Hertz through their **native test APIs**, matching how
each framework benchmarks itself:

- **Fiber:** Construct `fasthttp.RequestCtx` directly, call `app.Handler(ctx)`.
  This exercises routing + middleware + JSON serialization without HTTP wire
  format overhead.
- **Hertz:** Use `ut.PerformRequest(engine, method, path, body, headers...)`.
  This exercises the full `route.Engine` pipeline without a network listener.

Both approaches are wrapped behind the `NativeGET`/`NativePOST` functions
from ADR-001's `Framework` struct, keeping the benchmark harness code clean.

A **cross-category caveat** is documented prominently in the README to warn
readers that absolute ns/op numbers between net/http frameworks and
Fiber/Hertz are not directly comparable due to differing test harness overhead.

## Consequences

### Positive

- **Fair representation** — each framework is measured using its own optimal
  test path, matching the numbers its maintainers would report.
- **Fiber ~3× faster than app.Test()** — the direct fasthttp path eliminated
  the artificial HTTP wire-format serialization penalty that `app.Test()`
  imposed. This historical measurement was observed during the rewrite and
  is consistent with Fiber's README benchmarks vs stdlib numbers.
- **Consistent with upstream** — our methodology matches Fiber's and Hertz's
  own benchmark suites, making cross-project comparisons meaningful.

### Negative

- **Apples-to-oranges caveat** — readers must understand that net/http
  frameworks (benchmarked via httptest) and native frameworks (benchmarked
  via direct handler calls) have different baseline overhead. The README
  caveat mitigates this but some readers will miss it.
- **Two code paths in harness** — `benchHTTP*` and `benchNative*` must be
  maintained in parallel. A bug in one path doesn't affect the other.

### Neutral

- Within each category (all net/http routers, or Fiber vs Hertz), comparisons
  remain perfectly valid since they share the same test harness.
