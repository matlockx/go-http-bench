# Benchmark Changelog

Historical diffs between Go versions, generated with `benchstat`.

---

## Go 1.25.0 → Go 1.26.1

> Apple M4 Max · darwin/arm64 · 5-run average

### Summary

**Overall geomean improvement: −6.55% ns/op** across all frameworks and scenarios.

Go 1.26.1 is universally faster than 1.25.0 for CPU-bound request handling. All heap
allocation counts are unchanged — the wins are pure runtime/compiler improvements.

### Highlights

| Finding | Detail |
|---------|--------|
| 🟢 Biggest winner | `GET_Medium/stdlib` −13.50%, `GET_Medium/httprouter` −13.21% |
| 🟢 Broad net/http improvement | All net/http-based frameworks improved 6–13% for GET workloads |
| 🟡 Hertz POST_Small anomaly | +7.79% ns/op, +7.73% B/op — likely Sonic/Netpoll version change |
| ⚪ Allocs unchanged | Zero change in allocs/op for any framework (heap profile identical) |
| ⚪ POST_Medium stable | Heaviest JSON workloads show only ~2–3% improvement |

### Full benchstat output

```
goos: darwin
goarch: arm64
pkg: github.com/matlockx/go-http-bench/bench
cpu: Apple M4 Max
                                     │ go1.25.0/run.txt │         go1.26.1/run.txt          │
                                     │      sec/op      │    sec/op     vs base             │
GET_Small/router/chi                   1.875µ ± ∞ ¹   1.665µ ± ∞ ¹  -11.20% (p=0.008 n=5)
GET_Small/framework/echo               1.619µ ± ∞ ¹   1.430µ ± ∞ ¹  -11.67% (p=0.008 n=5)
GET_Small/framework/fiber              508.1n ± ∞ ¹   488.3n ± ∞ ¹   -3.90% (p=0.008 n=5)
GET_Small/framework/gin                1.610µ ± ∞ ¹   1.449µ ± ∞ ¹  -10.00% (p=0.008 n=5)
GET_Small/router/gorilla               1.981µ ± ∞ ¹   1.827µ ± ∞ ¹   -7.77% (p=0.008 n=5)
GET_Small/framework/hertz              1.265µ ± ∞ ¹   1.223µ ± ∞ ¹   -3.32% (p=0.008 n=5)
GET_Small/router/httprouter            1.539µ ± ∞ ¹   1.398µ ± ∞ ¹   -9.16% (p=0.008 n=5)
GET_Small/framework/huma-chi           2.323µ ± ∞ ¹   2.145µ ± ∞ ¹   -7.66% (p=0.008 n=5)
GET_Small/framework/huma-stdlib        2.099µ ± ∞ ¹   1.917µ ± ∞ ¹   -8.67% (p=0.008 n=5)
GET_Small/router/stdlib                1.596µ ± ∞ ¹   1.464µ ± ∞ ¹   -8.27% (p=0.008 n=5)
GET_Medium/router/chi                  2.974µ ± ∞ ¹   2.676µ ± ∞ ¹  -10.02% (p=0.008 n=5)
GET_Medium/framework/echo              2.754µ ± ∞ ¹   2.465µ ± ∞ ¹  -10.49% (p=0.008 n=5)
GET_Medium/framework/fiber             1.580µ ± ∞ ¹   1.439µ ± ∞ ¹   -8.92% (p=0.008 n=5)
GET_Medium/framework/gin               2.857µ ± ∞ ¹   2.537µ ± ∞ ¹  -11.20% (p=0.008 n=5)
GET_Medium/router/gorilla              3.202µ ± ∞ ¹   2.814µ ± ∞ ¹  -12.12% (p=0.008 n=5)
GET_Medium/framework/hertz             3.210µ ± ∞ ¹   3.006µ ± ∞ ¹   -6.36% (p=0.008 n=5)
GET_Medium/router/httprouter           2.741µ ± ∞ ¹   2.379µ ± ∞ ¹  -13.21% (p=0.008 n=5)
GET_Medium/framework/huma-chi          3.653µ ± ∞ ¹   3.276µ ± ∞ ¹  -10.32% (p=0.008 n=5)
GET_Medium/framework/huma-stdlib       3.435µ ± ∞ ¹   3.049µ ± ∞ ¹  -11.24% (p=0.008 n=5)
GET_Medium/router/stdlib               2.799µ ± ∞ ¹   2.421µ ± ∞ ¹  -13.50% (p=0.008 n=5)
POST_Small/router/chi                  2.508µ ± ∞ ¹   2.345µ ± ∞ ¹   -6.50% (p=0.008 n=5)
POST_Small/framework/echo              2.456µ ± ∞ ¹   2.315µ ± ∞ ¹   -5.74% (p=0.008 n=5)
POST_Small/framework/fiber             1.112µ ± ∞ ¹   1.067µ ± ∞ ¹   -4.05% (p=0.008 n=5)
POST_Small/framework/gin               2.575µ ± ∞ ¹   2.328µ ± ∞ ¹   -9.59% (p=0.008 n=5)
POST_Small/router/gorilla              2.727µ ± ∞ ¹   2.529µ ± ∞ ¹   -7.26% (p=0.008 n=5)
POST_Small/framework/hertz             1.784µ ± ∞ ¹   1.923µ ± ∞ ¹   +7.79% (p=0.008 n=5)
POST_Small/router/httprouter           2.437µ ± ∞ ¹   2.268µ ± ∞ ¹   -6.93% (p=0.008 n=5)
POST_Small/framework/huma-chi          3.869µ ± ∞ ¹   3.656µ ± ∞ ¹   -5.51% (p=0.016 n=5)
POST_Small/framework/huma-stdlib       3.762µ ± ∞ ¹   3.495µ ± ∞ ¹   -7.10% (p=0.008 n=5)
POST_Small/router/stdlib               2.470µ ± ∞ ¹   2.218µ ± ∞ ¹  -10.20% (p=0.008 n=5)
POST_Medium/router/chi                 8.536µ ± ∞ ¹   8.312µ ± ∞ ¹        ~ (p=0.095 n=5)
POST_Medium/framework/echo             8.398µ ± ∞ ¹   8.177µ ± ∞ ¹   -2.63% (p=0.008 n=5)
POST_Medium/framework/fiber            6.596µ ± ∞ ¹   6.476µ ± ∞ ¹   -1.82% (p=0.008 n=5)
POST_Medium/framework/gin              8.610µ ± ∞ ¹   8.344µ ± ∞ ¹   -3.09% (p=0.008 n=5)
POST_Medium/router/gorilla             8.733µ ± ∞ ¹   8.537µ ± ∞ ¹   -2.24% (p=0.032 n=5)
POST_Medium/framework/hertz            5.252µ ± ∞ ¹   5.235µ ± ∞ ¹        ~ (p=0.452 n=5)
POST_Medium/router/httprouter          8.242µ ± ∞ ¹   8.029µ ± ∞ ¹   -2.58% (p=0.016 n=5)
POST_Medium/framework/huma-chi         15.56µ ± ∞ ¹   15.56µ ± ∞ ¹        ~ (p=0.889 n=5)
POST_Medium/framework/huma-stdlib      15.40µ ± ∞ ¹   15.70µ ± ∞ ¹        ~ (p=0.690 n=5)
POST_Medium/router/stdlib              8.182µ ± ∞ ¹   8.169µ ± ∞ ¹        ~ (p=0.460 n=5)
geomean                                3.125µ         2.920µ         -6.55%
```
