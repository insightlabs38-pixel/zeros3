# LR604: raw staging window memory, measured per isolated process

Test-only MA1828 over MA1826 on pinned DF79. Three rotated pairs on
768 × 64 KiB records for each of deterministic independent and Go
source-derived bytes; each arm runs in a fresh process. Sample Linux
`/proc/self/statm` every 2 ms through repack after a fixture GC.
The counters are resident-page estimates, not an exact RSS high-water mark.

| Corpus | Allocated MB (verify-only → window reuse) | Pre-repack sampled RSS MB | Median sampled increase MB |
|---|---:|---:|---:|
| Independent | 47.44 → 12.61 | 127.25 → 114.43 | 0.61 → 2.15 |
| Go source-derived | 46.40 → 12.61 | 116.15 → 111.80 | 0.55 → 0.25 |

The allocation win repeated. The median incremental RSS change was mixed,
and pre-repack baselines differed substantially; no peak-memory win is
established. This arm reserves 8,394,240 bytes for two windows, not just
the RSS increment. Wall medians were similar despite large outliers.
All 12 arms copied 576 records, wrote 37,787,984 bytes and passed all
36 signed post-reopen ranges. Check larger and mixed records before
generalizing the scope.

Reproduce using MA1826 and MA1828, the adjacent Go test, LR596 corpus and
the signed test fixture. Compile a test binary, then run one fresh process
for each `TestLR604RawStageResidentMemory/authentic={false,true}/pair=0/arm={0,1}`
in three rotated rounds with ext4 GOTMPDIR.
