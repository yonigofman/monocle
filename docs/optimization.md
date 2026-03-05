# Resolution Optimization

Monocle resolves `@get(...)` placeholders by shelling out to `npx nx show projects`. With multiple placeholders this quickly becomes the dominant bottleneck, since each call takes 1–3 seconds.

This document explains the two optimizations that reduce total wall-clock time by ~4x.

## The Problem

Given a typical CI input with 6 placeholders:

```
affected/app, affected/lib, unaffected/app, unaffected/lib, all/app, all/lib
```

Each is resolved sequentially, and the `unaffected` status internally computes `all - affected`, meaning it makes **two** nx calls under the hood:

```
unaffected/app  → nx(all/app) + nx(affected/app)   ~3.7s
unaffected/lib  → nx(all/lib) + nx(affected/lib)   ~3.6s
all/app         → nx(all/app)          [duplicate]  ~1.4s
all/lib         → nx(all/lib)          [duplicate]  ~1.4s
affected/app    → nx(affected/app)     [duplicate]  ~2.2s
affected/lib    → nx(affected/lib)     [duplicate]  ~2.3s
────────────────────────────────────────────────────
Total: 8 sequential nx calls                       ~14.6s
```

Only **4 unique queries** exist (`all/app`, `all/lib`, `affected/app`, `affected/lib`), but 8 are executed.

## Optimization 1: CachedStrategy

**File:** `pkg/monorepo/cache.go`

A `CachedStrategy` wraps any `Strategy` interface and memoizes results keyed by `(status, typeHint)`.

```
┌──────────────────────────┐
│       Resolver           │
│  (parallel goroutines)   │
└──────────┬───────────────┘
           │ GetProjects(status, opts)
           ▼
┌──────────────────────────┐
│     CachedStrategy       │
│  cache: map[key]result   │
│  mu:    sync.Mutex       │
└──────────┬───────────────┘
           │ cache miss → delegate
           ▼
┌──────────────────────────┐
│      nxStrategy          │
│  exec: npx nx show ...   │
└──────────────────────────┘
```

### How it works

1. Build a cache key from `status + "/" + typeHint` (e.g. `"all/app"`)
2. Lock, check cache → if hit, return immediately
3. On miss, unlock, call the inner strategy, lock, store, unlock

### Impact

The `unaffected` handler in `nxStrategy.GetProjects` internally calls `GetProjects(all, ...)` and `GetProjects(affected, ...)`. With caching, those calls hit the cache if another goroutine already resolved them. This alone eliminates **4 of the 8 nx calls**.

## Optimization 2: Parallel Resolution

**File:** `pkg/ciinput/resolver.go`

When resolving a `map[string]interface{}` (which is how inputs appear after Ruby Hash parsing), each entry is resolved **concurrently** in its own goroutine.

```
                  map[string]interface{}
                  ┌──────────────────┐
                  │ affected_apps    │──► goroutine 1 ──► @get(affected,app)
                  │ affected_libs    │──► goroutine 2 ──► @get(affected,lib)
                  │ unaffected_apps  │──► goroutine 3 ──► @get(unaffected,app)
                  │ unaffected_libs  │──► goroutine 4 ──► @get(unaffected,lib)
                  │ all_apps         │──► goroutine 5 ──► @get(all,app)
                  │ all_libs         │──► goroutine 6 ──► @get(all,lib)
                  │ liquibase        │──► goroutine 7 ──► passthrough (true)
                  └──────────────────┘
                           │
                     chan mapResult
                           │
                     ▼ collect & build output map
```

### Implementation

- A `sync.WaitGroup` tracks goroutine completion
- Results flow through a buffered `chan mapResult`
- A closing goroutine calls `wg.Wait()` then `close(results)`
- The main goroutine drains the channel, applying `omitempty` filtering
- The `OnTrace` callback is guarded by `traceMu sync.Mutex` for thread safety

## Combined Effect

With both optimizations active, the execution timeline looks like this:

```
Time  0s ──────── 1s ──────── 2s ──────── 3s ──────── 4s
       │           │           │           │           │
   g1: ├───── all/app ────────┤           │           │
   g2: ├───── all/lib ────────┤           │           │
   g3: ├──────── affected/app ────────────┤           │
   g4: ├──────── affected/lib ────────────┤           │
   g5: ├──────── unaffected/app ──── (cache hit x2) ──┤
   g6: ├──────── unaffected/lib ──── (cache hit x2) ──┤
       │           │           │           │           │
       ▼           ▼           ▼           ▼           ▼
                                                  ~3.5-4s
```

- `all/*` and `affected/*` run in parallel (~1.4s and ~2.3s respectively)
- `unaffected/*` starts its own `GetProjects(all, ...)` + `GetProjects(affected, ...)` calls, but these hit the cache once the other goroutines complete
- The total wall time converges to roughly the **slowest single resolve** (~3.5–4s)

**Result: ~14.6s → ~3.5–4s (roughly 4x speedup)**

## Verbose Timing

Run with `--verbose` to see a latency table printed to stderr:

```
.\monocle.exe --tool nx --verbose --include '[...]'
```

```
--- Latency Report ---
Step           Details                                   Duration
Bootstrap      CLI initialization                        0s
Parse          Ruby Hash Parsing                         0s
Resolve [1]    @get(status=affected,type=app)            2.24s
Resolve [2]    @get(status=all,type=app)                 1.38s
Resolve [3]    @get(status=unaffected,type=app)          0.01s  ← cache hit
...
Resolve (Sum)  Total Resolve step                        3.71s
Marshal        YAML generation                           0s
Total                                                    3.72s
----------------------
```
