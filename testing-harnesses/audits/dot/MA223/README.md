# MA223: Sparse snapshot row copies are not the native bottleneck

**NEGATIVE_WITH_EVIDENCE for a default change.** The existing
changes-only reader appends unchanged base entries one by one before
encoding and proving canonical target bytes. Bulk copying exact
sorted spans is cheaper on some arrays, but the native descriptor
serialization and digest dominate.

On a controlled reusable-output panel of 131,072 rows the short-scan/
gallop copy was .23× stock on sparse edits, .20× on a single tail
edit, and .31× on bursts. Dense edits lost, and an unguarded binary
seek was 3.39× stock on the dense control. Four modes (including a
duplicate stock arm) matched all 480 complete row orders and an
independent base rehash. The initial allocation-inclusive microbench
had incoherent no-edit timings; no speed claim draws from it.

**Native confirmation:** 120 initial and 180 GC-controlled descriptor
merges. Include a physically identical stock A/A arm and force the
allocation state before timing. Every output byte and base owner
remained identical. At 65,536 rows:

| Edits | Guarded / stock wall | Identical stock / stock | Heap |
|---|---:|---:|---:|
| Sparse | 1.013× | 1.006× | 118.18 MB both |
| Tail | .979× | 1.036× | 118.16 MB both |
| Bursts | .999× | 1.012× | 118.18 MB both |

The 8,192-row tail ratio was .887×, while its identical-stock
ratio was 1.209×; not a robust integrated win. Preserve the exact
tested lab patch only. No race or full production promotion run
was necessary for this no-change disposition. Future work should
isolate canonical snapshot-frame assembly itself (including proof),
not optimize the merge loop again without a new workload signal.
