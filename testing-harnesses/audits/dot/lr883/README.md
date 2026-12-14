# LR883: Detached roster arena versus front coding

[Primary papers](SOURCES.md) motivate a first-key index over restart
blocks. Reproduce with `python3 lr883/roster.py` and the pinned curl
and libarchive archives. Source file names are real; UUID-shaped IDs,
duplicate sessions, replicated tenant prefixes and SHA-like keys
are explicitly synthesized controls. Every key/ID decoded exactly
and 28,800 flat compound-marker pages matched the sorted oracle.

Price the ordinary detached arena at 40 bytes per row plus copied
key and 36 ID bytes. Charge compressed keys, separate unchanged time
and ID columns, and full restart anchors. At a 16-row restart:

| Shape | Rows | Arena → front-coded | Reduction |
| --- | ---: | ---: | ---: |
| curl source | 4,815 | 475 → 356 KB | 25% |
| libarchive source | 1,772 | 207 → 144 KB | 31% |
| curl, 11 tenants | 52,965 | 5.86 → 4.00 MB | 32% |
| curl, 16 tenants | 77,040 | 8.53 → 5.82 MB | 32% |
| SHA-like keys | 7,088–19,260 | measured separately | 7–8% |

p95 skipped decoded rows were 16 at restart 16. The 11-tenant curl
shape crosses under the 4 MiB *logical* footprint target; the 16
shape still does not qualify. No allocator, elapsed, writer-lock,
grouped cursor or overlay merge costs credited. Use the detached
uncompressed version first; this narrower compression candidate
needs a measured near-cap workload before further complexity.
