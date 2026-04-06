# Benchmark Results — Go 1.26.1

> Tested on Apple M4 Max · Go 1.26.1 · darwin/arm64 · 5 runs averaged (benchstat)

Raw data: [`run.txt`](./run.txt)

## GET /small/{id} — ~100 bytes JSON response (lower is better)

| Rank | Framework | ns/op | B/op | allocs/op | vs stdlib |
|:----:|-----------|------:|-----:|----------:|:---------:|
| 🥇 | **fiber** | 488 | 1,707 | 9 | 3.00× faster |
| 🥈 | **hertz** | 1,222 | 3,959 | 31 | 1.20× faster |
| 🥉 | **httprouter** | 1,398 | 6,209 | 20 | 1.05× faster |
| 4 | stdlib | 1,464 | 6,193 | 20 | — |
| 5 | gin | 1,444 | 6,248 | 20 | ~same |
| 6 | echo | 1,431 | 6,232 | 20 | ~same |
| 7 | chi | 1,661 | 6,890 | 23 | 1.13× slower |
| 8 | gorilla | 1,827 | 7,339 | 27 | 1.25× slower |
| 9 | huma-stdlib | 1,914 | 6,511 | 27 | 1.31× slower |
| 10 | huma-chi | 2,155 | 7,210 | 30 | 1.47× slower |

## GET /medium/{id} — ~1KB JSON response (lower is better)

| Rank | Framework | ns/op | B/op | allocs/op | vs stdlib |
|:----:|-----------|------:|-----:|----------:|:---------:|
| 🥇 | **fiber** | 1,457 | 2,903 | 12 | 1.66× faster |
| 🥈 | **httprouter** | 2,378 | 7,385 | 23 | 1.02× faster |
| 🥉 | **stdlib** | 2,423 | 7,369 | 23 | — |
| 4 | echo | 2,486 | 7,409 | 23 | 1.03× slower |
| 5 | gin | 2,546 | 8,068 | 23 | 1.05× slower |
| 6 | chi | 2,671 | 8,067 | 26 | 1.10× slower |
| 7 | gorilla | 2,815 | 8,517 | 30 | 1.16× slower |
| 8 | huma-stdlib | 3,051 | 7,839 | 30 | 1.26× slower |
| 9 | hertz | 3,016 | 6,579 | 35 | 1.24× slower |
| 10 | huma-chi | 3,281 | 8,541 | 33 | 1.35× slower |

## POST /small — ~100 bytes JSON decode → encode (lower is better)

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

## POST /medium — ~1KB JSON decode → encode (lower is better)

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
