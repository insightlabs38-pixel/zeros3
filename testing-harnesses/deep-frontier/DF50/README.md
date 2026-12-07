# DF50 · Unified cache lifecycle, precise invalidation, compositional reuse

**Verdict: DF50_PARTIAL.** Two mechanisms adopted and confirmed on frozen holdouts with every mandatory lane
green. Partial because the compositional question for P was answered by measurement only (no logical/physical
split built, handed to DF51), the churn rule R8 was not exercised by its holdout family, and the authority
generation that guards authority-derived entries is store-global.
[Design](DESIGN.md) · [Method](METHOD.md) · [Frozen rules](FROZEN.md) · [Ledger](LEDGER.md) ·
[Ideas](IDEAS.md) · [Reproduce](REPRODUCE.md) · [Handoff](HANDOFF.md)

## Where useful life was lost (Phase A, DF49 close)
- Every history prune emptied the manifest, chunk and compiled-program caches. The online runner prunes before
  each pass that has versions to prune, so with retention and any overwrites every pass discarded the hot set.
  The caches are keyed by content, not location; only descriptors need a physical purge.
- The canonical build (`go build zeros3.go`) has no VCS stamp. An edited producer that was not regenerated
  trusted the stale `rgProducerSums`: 114 stale P hits, planned bytes different from its own cache-off run.
- P changed at 14 of 26 releases DF24 -> DF50dev; **none** through pricing alone (D45-I1's premise). Physical
  coders account for 2-3, admission plumbing 1, policy structs 2-3, real codec/matcher/planner changes the rest.

## Mechanisms (zeros3.go; DESIGN.md)
- **D50-D1 precise purge.** A prune retires exactly the manifest digests no row of their key still names.
  Served-read entries carry the reading manifest's digest and authority generation. Prune, compaction and repack
  evict retired, untagged, older-generation and no-longer-stored entries; everything else stays warm. Fences:
  chunk epoch, shard and program generations, a 16384-digest tombstone ring. Overflow or an unknown digest falls
  back to the wholesale purge, as Verify and repair always do. No format, no persistence, no proof role.
- **D50-D2 source guard.** `//go:embed zeros3.go`; the producer table is trusted only when the embedded
  source's token digest equals the generated `rgProducerSource`. Other builds keep the executable identity.

## Confirmation (signed HTTP, local loopback; FROZEN.md)
| rule | h50 (engine 718cbe01) | h50b (fresh seeds, repaired engine 30c6e903) |
|---|---|---|
| R1 exact GETs, no cached entry outside a fresh live set, verify -deep | PASS | PASS |
| R2 hot read CPU geomean <= 0.85, each <= 0.95 | PASS 0.801 (0.70 / 0.83 / 0.89) | PASS 0.794 (0.74 / 0.82 / 0.83) |
| R3 hot p99 <= 1.00 | PASS 0.73-0.79 | PASS 0.76-0.89 |
| R4 scan control <= 1.05 | PASS 0.917 | PASS 0.911 |
| R5 purge cost <= +2 ms | PASS +0.0-0.05 ms | PASS +0.04-0.06 ms |
| R6 cache budgets, read alloc <= 1.05 | PASS 0.75-0.98 | PASS 0.75-0.98 |
| R7 guard: M 0 stale hits, A2 reuses all, plans == cache-off | PASS | PASS |
| R8 churn family <= 1.05 | - | PASS 0.821 but vacuous (no body published); post-holdout forced churn 0.874 |
The repair between h50 and h50b came from the authority lane: entries of live objects whose records moved
onto bodies outlived a precise purge point. They now carry the authority generation and a presence check.

## Qualification (final zeros3.go de677b0e = h50b engine + source-map comments; test binary 004215cb)
- `fast` PASS. Strict root-qualify PASS: 2304 = 2056 pass + 248 policy skip; +9 DF50 tests, none removed,
  no PASS->SKIP (`raw/qual`); costs and baseline refreshed.
- Authority PASS, no acknowledgement: hook 1947 + 237, native 109 + 11; G1 ledger exit 0 (314 tests, 36 inv.).
- Targeted race 100 selected: 99 pass + 1 env-gated skip. Static PASS (stdlib only; reproducible -trimpath
  build). DF49 and DF50 binaries alternating on one store: every verify -deep clean. Mutants 16/16 killed.
- NOT RUN: fuzz (no parser of untrusted input or format), SIGKILL (no durable state), full race, WAN/real cloud.

## Costs and limits
+4.8 MB binary and 70-105 ms per optimizing process (guard); DF49 -> DF50 upgrade misses every producer kind
once. Any body publish drops authority-derived serving entries at the next purge point (D50-I9). Untagged
snapshot/replica reads stay cold across purge points (D50-I6). Plan-cache lifecycle unchanged (D50-I7).
