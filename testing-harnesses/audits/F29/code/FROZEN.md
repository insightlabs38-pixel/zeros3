# F29 frozen evaluation and confirmation rules

Committed before any confirmation family is fetched or generated and before the interleaved A/B runs.
Nothing below changes after this commit; a later deviation is reported as a deviation in README.

## Confirmation families (untouched: `git grep` over all 197 origin refs finds none of these names in
testing-harnesses; generator seeds never used)
- c-fastglob: npm `fast-glob`, files, fetch25 `pick` rule ("3.", 1, 6), min file 1 KiB (small-store, many small files)
- c-picomatch: npm `picomatch`, files, ("2.", 1, 6), min 1 KiB (small-store)
- c-anyhow: crates.io `anyhow`, crate files, ("1.0.", 10, 8), min 1 KiB (small-store, Rust source)
- c-oxlint: npm `@oxlint/linux-x64-gnu`, files, ("0.", 4, 5), min 1 MiB (large native binary, the compute case)
- c-sqlite, c-ext4, c-blk, c-ins, c-repeat: gen_update.py families with seeds 3001..3005 (dev used 2901..2905)
If a registry rule yields fewer than 3 versions, the family is reported as unavailable, not replaced.

## Hypotheses and decision rules
- H1 (exact reuse patch, ZEROS3_F29_REUSE=3 vs 0, same binary): F29OUT digest identical in every paired run
  (any mismatch rejects H1). Optimize CPU: per family, 3 interleaved pairs ABABAB plus one A/A pair (two mode-0
  runs). Accept "faster" on a family when every B < every A and the median paired reduction exceeds 3x the A/A
  CPU difference. Report RSS (maxrss) per mode; a median RSS rise above 1.5x is reported as the cost.
- H2 (small-store seal, F29_SEALMIN_KIB=64 vs default): on confirmation stores whose s2 physical is < 8 MiB,
  s4 physical falls >= 2x and read p99 stays within 2x. Single run each (deterministic bytes).
- H3 (record context, modeled): on confirmation update families and the largest object of each real family,
  per-record zstd-19 at 80 KiB is >= 1.5x whole-object zstd-19 on at least half of them.
- H4 (dead after removal): under default maint, dead (unreferenced pack records) >= 15% of s4 physical in at
  least two confirmation stores that delete or prune.
- H5 (positional extent update, modeled): for c-blk and c-sqlite, a fixed-4 KiB changed-extent patch (zstd-19 per
  version) is within 1.5x of the engine's stored delta bytes; for c-ins it is >= 2x larger (shifting edits).
Policies: default for all; deep only where named. Stages sogsPgsDgs, keep-last 2, delete every 3rd key.
