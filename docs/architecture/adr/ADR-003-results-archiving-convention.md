# ADR-003: Results Archiving and Cross-Version Comparison

**Status:** accepted
**Date:** 2026-04-06 (retroactive — original decision in commit `fcd465b`)

## Context

Benchmark numbers are only useful when you can compare them across Go versions,
hardware, or code changes. Without a structured archiving convention, results
get lost in CI logs or local files that are never committed.

We needed a way to:

1. **Preserve raw benchmark output** for each Go version so results are
   reproducible and auditable.
2. **Generate human-readable summaries** per version (tables, charts).
3. **Produce cross-version diffs** using `benchstat` to quantify improvement
   or regression.
4. **Keep it simple** — no database, no external service, just files in git.

## Decision

Adopt a **directory-per-Go-version** convention under `results/`:

```
results/
├── CHANGELOG.md          # Curated cross-version analysis + benchstat highlights
├── go1.25.0/
│   ├── run.txt           # Raw `go test -bench` output (benchstat-compatible)
│   └── README.md         # Human-readable tables for that version
└── go1.26.1/
    ├── run.txt           # Raw `go test -bench` output
    ├── diff.txt          # Auto-generated benchstat diff vs previous version
    └── README.md         # Human-readable tables for that version
```

`CHANGELOG.md` is manually curated from the `diff.txt` output — it adds
analysis highlights and editorial context that raw benchstat numbers lack.
The baseline version (go1.25.0) has no `diff.txt` since there is nothing
to compare against.

The `make bench-save` target automates this:

1. Detects the current Go version from `go version`.
2. Runs the full benchmark suite with `-count=5` for statistical significance.
3. Saves raw output to `results/$(GO_VERSION)/run.txt`.
4. If a previous version's `run.txt` exists, automatically runs `benchstat`
   to generate a diff.

The root `README.md` always reflects the latest run, with a version history
table linking to each archived result. `results/CHANGELOG.md` contains the
full `benchstat` diff output with analysis highlights.

## Consequences

### Positive

- **Git is the database** — no external tooling needed, results are versioned
  alongside the code that produced them.
- **Reproducible** — raw `run.txt` files can be re-analyzed with `benchstat`
  at any time.
- **One-command workflow** — `make bench-save` handles archiving and comparison.
- **Auditable history** — anyone can verify claims in the README against the
  raw data in `results/`.

### Negative

- **Manual README updates** — the root README charts and tables must be
  updated by hand (or by AI) after each new run. There is no automation to
  regenerate them from `run.txt`.
- **Binary size growth** — raw benchmark output files are small (~5KB each)
  but accumulate over time. This is negligible for this project.

### Neutral

- Requires `benchstat` to be installed for cross-version comparison
  (`go install golang.org/x/perf/cmd/benchstat@latest`). The `make compare`
  target checks for this and prints an install command if missing.
