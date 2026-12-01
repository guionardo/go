# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [v1.10.0] — 2026-11-30

### Fixed
- `cache/mem` no longer mutates the ordered store while holding a read lock when
  expired entries are read concurrently.
- `cache.SingleflightGetOrSet` now coalesces by the comparable key itself, so
  distinct keys with the same string representation cannot share a load.

### Documentation
- Clarified the typed-key singleflight behavior and provider key serialization
  caveat in the cache documentation.

## [v1.6] — 2026-08-08

### Added
- `SingleflightGetOrSet[K, V]` shared helper — dedups concurrent GetOrSet misses on the same key across all 5 providers
  - `Do` (blocking) entry point — context-blind by design: the setter runs once in the leader's goroutine
    with the leader's context, so a caller that cancels still waits for the leader (no `DoChan`, no
    cancellation sentinel)
  - Setter panic recovery → `*cache.PanicError` typed error
  - Double-check Get inside the group (clobber guard)
- Provider integration — all 5 providers delegate GetOrSet through the shared helper
  - redis/valkey preserve historical error prefixes
  - valkey initErr guard stays provider-side
  - Generation-tombstone re-check prevents delete-during-flight resurrection
- `BatchCache[K, V]` embedding interface — backward compatible with `Cache[K, V]`
  - `MGet(ctx, keys ...K) map[K]V` — returns only found keys
  - `MSet(ctx, items map[K]V, ttl ...time.Duration)` — single optional TTL, `errors.Join` accumulation
  - `MDel(ctx, keys ...K)` — idempotent multi-key delete
- Provider-optimal batch strategies:
  - mem: single lock acquisition (RLock/Lock once per batch)
  - memcache: native `GetMulti` for MGet, goroutine-per-key for MSet/MDel
  - redis/valkey: pipelines (go-redis Pipeline / valkey-go DoMulti)
  - postgres: `SendBatch` with INSERT ON CONFLICT upsert pattern
- 7 batch E2E subtests across all 5 providers (testcontainers-go)
- Benchmark suite quantifying the dedup and batching wins:
  - `BenchmarkSingleflightGetOrSet` — thundering-herd at concurrency 10/50/100/500
  - `BenchmarkBatch` — MGet/MSet/MDel at batch sizes 1/10/100/1000
  - Naive vs singleflight comparison for herd; native batch vs per-key fallback for batch ops
  - All 5 providers benchmarked (mem always, redis/valkey/memcache/postgres Docker-gated)

### Changed
- `Cache` interface `GetOrSet` setter signature: `func() (V, error)` → `func(context.Context) (V, error)` (v1.6 breaking change)
- All 5 providers refactored from hand-rolled GetOrSet → shared `concreteCache` / `cacher` architecture
- Providers return `BatchCache[K, V]` from `New()` (backward compatible via embedding)
- Makefile: added `benchmark` (-benchtime=1s -count=5 -benchmem) and `benchmark-quick` targets

## [v1.5] — 2026-07-21

### Added
- `release` package: complete self-update mechanism for Go CLI tools via GitHub Releases
  - Version detection from `debug.ReadBuildInfo()` using hashicorp/go-version
  - `CheckForUpdate`, `DownloadUpdate`, `PerformSelfUpdate` with functional options (`WithOwner`, `WithRepo`, `WithGitHubToken`)
  - Two-phase SHA256 verification (go-digest at download + stdlib at swap)
  - File-lock concurrency protection (`.update.lock`)
  - Swapper binary for atomic backup-rename-replace with automatic rollback
  - Platform support: Linux amd64, macOS amd64/arm64, Windows amd64
  - `Asset.Download` with go-digest checksum verification
  - `Asset.Digest` field for release metadata integration
- `cmd/example-updater`: minimal CLI demo of the self-update flow
- `doc.go` for every library package (21 packages) with comprehensive Go documentation
- `release/README.md` with full API reference, architecture diagram, and GitHub workflow examples (Go, Python, .NET)
- GitHub Actions release workflow with multi-platform asset building and digest computation

### Changed
- Makefile: added `swapper`, `swapper-linux`, `swapper-darwin`, `swapper-windows`, `swapper-clean` targets
- `.gitignore`: swapper binary pattern exclusions
- README.md: restructured with package index table; added release package section
- Moved package doc comments from source files to canonical `doc.go` files (resolves godoclint)

### Fixed
- `release.GetLatestRelease`: added `githubClient` with `CheckRedirect` (SSRF mitigation)
- `release.GetLatestRelease`: fixed `vnd` typo in Accept header, added `defer response.Body.Close()`
- Swapper: added `--target` flag for correct self-replacement path

## [v1.4] — 2026-07-21

### Added
- Generic `Cache[K, V]` interface with 5 providers: in-memory, Redis, Valkey, Memcache, Postgres
- In-memory cache provider with background TTL sweep and concurrent-safe access
- Redis cache provider via go-redis/v9 with JSON serialization and functional options
- Valkey cache provider via valkey-go with sub-second TTL support (PX command)
- Memcache cache provider via gomemcache with goroutine-per-call context wrapping
- Postgres cache provider via pgx/v5 with UNLOGGED table, pg_prewarm, and background TTL sweep
- 50 E2E integration tests across all 5 providers using testcontainers-go
- Build-tag separation (`e2e`) for Docker-dependent tests

### Changed
- Makefile: `test-e2e` target passes `-tags=e2e` for build-tag separation

## [v1.3]

### Added
- Initial release with utility packages: config, flow, fraction, httptest_mock, mid, path_tools, reflect_tools, set, shell_tools, time_tools, br_docs

### Changed
- **config**: Fixed deadlock in `loadStaticConfiguration`; improved test coverage from 41% to 97%
- **set**: Added `example_test.go` with usage examples; minor improvements
- **mid**: Fixed `TestCollect` calling `MachineID()` instead of each collector; improved test coverage from 68% to 100%
- **time_tools**: Added example tests; parser improvements
- **shell_tools**: Added example tests; minor refactoring
- **reflect_tools**: Minor improvements
- **path_tools**: Cross-platform improvements; added example tests
- **httptest_mock**: Added example tests; handler and mock improvements
- **flow**: Added example tests; minor improvement
- **fraction**: Added example tests
- **CI**: Added `contents: read` permission to GitHub Actions workflow
