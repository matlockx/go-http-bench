# Benchmark Results — Go 1.25.0

> Tested on Apple M4 Max · Go 1.25.0 · darwin/arm64 · 5 runs averaged (benchstat)

Raw data: [`run.txt`](./run.txt)

## GET /small/{id} — ~100 bytes JSON response (lower is better)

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

## GET /medium/{id} — ~1KB JSON response (lower is better)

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

## POST /small — ~100 bytes JSON decode → encode (lower is better)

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

## POST /medium — ~1KB JSON decode → encode (lower is better)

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
