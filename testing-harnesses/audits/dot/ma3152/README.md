# MA3152 — reuse two physical-proof buffers per scrub worker

Exact DF95/96 owner; native experiment with the original owner scrub
compiled in the same process as an independent baseline. Forty short
raw packs, 36 mixed-codec packs, and 16 near maximum-width packs,
one and four workers, three paired rounds and a same-code control.

| Shape | Stock allocated | Candidate allocated |
| --- | ---: | ---: |
| Short raw | 11.8 MB | 1.56–2.34 MB |
| Mixed | 19.5–19.7 MB | 1.15–2.73 MB |
| Near maximum width | 21.1 MB | 17.2–18.0 MB |

All 54 captures identical in ordinary and race phases. Actual signed
offloaded individual and bundled scans retained the same 12 GETs and
13,031,826 wire bytes. Existing targeted repair, resume, and physical
publication checks still pass. The saving is **cumulative Go allocation**,
not RSS or throughput; each worker may retain its two 256 KiB scratch
areas until done. The independent MA3161 gate stamps, retests, and builds
the standalone patch without grouping or cursor changes.
