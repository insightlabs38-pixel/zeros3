# MA2668: avoid unused raw-bundle decode buffers

DF90 reserves bounded decode slots for ordered full and delta reads.
Raw records verify directly in their payload buffer. Do not allocate
an unused decode buffer for them; keep the same conservative in-flight
byte accounting. Independently, format the per-record digest label only
when its read is short, preserving the same error and ordering.

Five-run medians, total bytes allocated per verified full read:

| CMake archive and engine-source fixture | Stock | Skip raw scratch | Both |
|---|---:|---:|---:|
| Raw | 18.98 MB | 10.06 MB | 10.03 MB |
| Mixed compression | 18.29 MB | 13.72 MB | 13.69 MB |
| With 384 small objects | 19.58 MB | 14.48 MB | 14.38 MB |

Lazy labels also remove ~3 allocations per ordinary chunk in the raw
lane (972 → 243 total before the scratch change). The combined mixed
lane median was ~6.7% slower; do not advertise a speedup. These are
reader allocations, not peak RSS, import elapsed, or disk savings.

All variants returned exact ordered chunk digests, encoded-record
checksums, and reports. The native full/delta lifecycle, error order,
canonical export, and import format controls are included.

Base DF89/DF90 engine `fdb3c553890488ad1c9da2f38c94a96513e60944`.
Use `bundle-reader-scratch-and-labels.patch` as an independent memory
patch. The two changes can also be generated separately by selecting
`raw` or `labels` instead of `both` in `generate.py`. No policy,
format, verification, or worker count changed.

Five focused and five race groups passed. The sealed engine can be
regenerated from candidate blob `297b8fdbbfe9c6f5dd59375e77f189b18a91cc43`.
