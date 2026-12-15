# MA3918 / MA3932: physically allocated blocks after bounded maintenance

Paired stock and exact ≤12 same-tier mask selection on two native
geometries and four budgets at each body scale, with real repack,
retirement, exact survivor checks, deep reopen, and ext4 Stat.Blocks
(512-byte units). 24 ordinary and 24 race pairs matched physical
outcomes. No upstream engine change.

| Body scale | Smaller logical pack total | Smaller ext4 allocation | Largest extent saving | Largest fewer bytes written |
|---|---:|---:|---:|---:|
| 1× | 3/8 | 3/8 | 8,192 B | 8,260 B |
| 8× | 4/8 | 3/8 | 61,440 B | 131,344 B |
| 32× | 0/8 | 0/8 | 0 B | 0 B |

The fourth 8× win was only 136 logical bytes, no released blocks.
At 32× both dropped fully dead packs but did not rewrite live data;
this is stock-fallback parity, not positive wide-repack evidence.
Isolated selector time at 8× median 0.58 → 0.99 μs. Not a maintenance
runtime claim; mixed-tier, versions, and staging remain guard
constraints. MA3942 independently creates genuinely competing wider
rewrite batches rather than scaling only bodies.
