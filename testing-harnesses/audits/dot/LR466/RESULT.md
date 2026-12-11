# LR466: restart blocks trade small-range speed for full-span work

On pinned integrated DF71/72, explicitly repacked the same cloned
stores with existing codecs; this does not run a new default policy.
Twelve 320 KiB objects per lane contain genuine source windows,
with four incompressible objects in the mixed lane. Verified packs
and 10,368 exact engine range responses across six interleaved
rounds. Engine caches were cleared per round, not the OS page cache.

| Lane | Mode | Pack-file MB | 4 KiB µs | 64 KiB µs | Full span µs |
|---|---|---:|---:|---:|---:|
| Source | Raw | 3.94 | 55.84 | 117.97 | 390.34 |
| Source | DEFLATE | 1.22 | 184.99 | 288.39 | 913.14 |
| Source | 16 KiB blocks | 1.32 | 135.76 | 278.54 | 1,146.50 |
| Source | 32 KiB blocks | 1.29 | 137.36 | 253.73 | 1,043.31 |
| Mixed | Raw | 3.94 | 50.92 | 102.79 | 406.04 |
| Mixed | DEFLATE | 2.12 | 146.41 | 210.99 | 855.31 |
| Mixed | 16 KiB blocks | 2.20 | 110.40 | 209.15 | 1,038.10 |
| Mixed | 32 KiB blocks | 2.17 | 109.00 | 213.96 | 980.12 |

32 KiB blocks beat ordinary DEFLATE for every 4 KiB pair in
both lanes, about 26% by median, for 2.3–5.2% more pack bytes.
They used more allocation on 4 KiB and were about 14–15% slower
for a full-span request by median. This fails the general-policy
gate. Test 32 KiB only as a range-heavy candidate on an independent
signed holdout; don't replace normal DEFLATE by default.
