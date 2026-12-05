# LR43 close: decoded-window cache admission

**PROMISING_NEEDS_VALIDATION**, with explicit negative results for changing
defaults. DF39 input a87a40f2; no wire, authority, or production branch changes.
Eleven primary full texts informed cost and concurrency controls (see
[SOURCES](SOURCES.md)); five native corpus types including a held-out executable.

- **An unretainable window is not necessarily wasted.** At 256 KiB, with 16
  executable windows touched twice, stock read 2,359,426 logical body bytes,
  decoded 262,144 output bytes, and retained none. Direct bypass read 2,097,282
  bytes (−11.1%), using the same 32 calls. But on eight simultaneous legacy
  stored-ZIP reads it replaced one 3,113,000-byte fill with eight independent
  reads (24,902,976 bytes); do not apply unconditional fit to stock.
- **Reader geometry changes the result.** After earlier exact clipping, the
  same eight simultaneous 128-byte queries read 16,384 B in one stock fill,
  1,024 B across eight fit reads, or 128 B in one exact-slice shared flight.
  All returned exact bytes. The short 133-byte tail still admitted and hit.
  Shared-flight tests verify seven joins, distinct offset/length keys, same
  transient error propagation, successful retry and zero retention. The
  candidate only coalesces identical small requests; different overlapping
  slices and large requests keep the bypass behavior. This is a bounded
  local research patch, not a default for remote or broadly concurrent reads.
- **No blanket delayed threshold.** At 1 MiB with exact geometry fixed,
  four-touch helped mixed stored ZIP (481,536→65,024 bytes) but worsened
  hot executable (441,956→809,672) and phase-shifting gzip
  (6,815,744→12,058,624). Geometry-aware delayed admission cut the two-touch
  stored-ZIP trace 264,192→4,096 B and mixed trace to 71,168 B, while hot ZIP
  increased 87,040→107,520 B. Under 512 KiB same-shard pressure, stored ZIP
  read 492,288→233,216 B and evicted 28→12, **despite** hits falling 12→4
  and calls rising 36→44; neither hit ratio nor byte count alone is sufficient.
- **Exact offline reference.** Separate direct, fill and hit costs, optional
  bypass, and free eviction when admitting. Independently checked against
  brute force on 300 variable-size traces. The byte-optimal clipped ZIP
  two-pass trace skips all fills (1,536 B); second-touch reads 99,072 B.
  A capped backwards-looking cost-debt rule cuts the mixed ZIP model
  333,312→65,024 B but hurts mixed gzip 6,815,744→10,485,760 B. Keep it a
  model, not a deployed heuristic. No asynchronous optimality or universal
  competitive-ratio claim.
- **Sharing has a price:** in three matched serial warm runs for 128-byte ZIP
  at 256 KiB, stock/fit/slice-sharing allocated 33,102 / 256 / 592 B per
  request (typically 7–8 / 4 / 8 allocations). Sum-of-work and allocation
  changes are reliable here; elapsed local microbenchmarks vary under load.
  Cost-only policy does not justify increasing metadata or enabling the
  experimental slice map without multi-client native path qualification.

Qualification: 33,552 variant and 6,870 full-stock exact trace queries,
270 cost cells, six native pressure lanes, four baseline/bypass race controls
and two slice-sharing race tests. B9 ordinary window-cache qualification
passed; no full-root suite. All twelve engine diffs reapply byte-identically.
Standalone engine build and go vet passed. Live-head qualification remains open.
