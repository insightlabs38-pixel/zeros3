# LR141: Batch allocation helps large ordinary listing pages

**PROMISING PREVIEW.** Fully decode persisted objects into small
request-owned slabs. Overlay entries remain immutable existing pointers.
Delay for first four persisted results, disable below 64 requested keys
and cap at 32 entries with a smaller final slab if known. The preview
changes no fields, cursors, ordering, checksums or on-disk bytes.

| Actual 1,000-requested-key page, four workers | Base → 32-slot adaptive allocations | Base → adaptive heap |
|---|---:|---:|
| Deep prefix, checkpoint | 2,756 → 1,878 | 229.9 → 233.9 KB |
| Deep prefix, edited overlay | 2,753 → 1,877 | 229.7 → 233.6 KB |
| Mixed prefix, checkpoint | 2,927 → 1,994 | 245.7 → 250.9 KB |

60 native cells; 2,484 timed rotated samples and 23,166 exact
page receipts. Warm in-process, no HTTP rendering or manifest work.
In one 1,000-row deep clean lane median 263 → 242 µs; after overlay
294 → 276 µs. Some widths break even or lose, and heap bytes increased
slightly. Folded and low-budget pages stayed on the original path.
The 64-slot arm reduced little additional allocator traffic.

The retained-result race test started from exact stock page bytes,
kept 1,000 owned entries through 240 concurrent list calls and closed
the store before re-reading the held results; all remained unchanged.
See [literature](SOURCES.md) and [reproduction](REPRODUCE.md).
Next: signed actual endpoint and independent result-slice capacity
ablation; do not promote based on native heap allocation count alone.

Exact preview SHA-256
002dc99868643f0b1d976b34fbc1cbc8516bd7f6d169c650d4a3a6f5e766b851.
Pinned native LIST cursor/XML/Unicode, large-overlay/consolidation and
producer identity checks passed under race (29.162 s). Zero-fuzz apply
reproduced the tested code.
