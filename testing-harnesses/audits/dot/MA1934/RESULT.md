# MA1934: Two-level exact posting directories are a memory tradeoff

The existing 16-bit wire geometry and verification are unchanged.
Replace each 256-entry group of decoded offsets with a uint32 base
and uint16 relative positions; a wider group retains exact uint32
entries. All 65,537 offsets match. All 2,048 probes per lane return
identical ordered results in all modes and repetitions.

| 262,144 postings | Typed CPU ms | Compact CPU ms | Read-on-demand CPU ms | Same typed/compact calls |
|---|---:|---:|---:|---:|
| Uniform | 1.57 | 1.96 | 2.01 | 2,048 |
| Native Go SSA-derived sketches | 3.47 | 3.27 | 3.76 | 9,312 |
| Clustered stress | 7.29 | 7.58 | 8.72 | 30,721 |

Four rotated repetitions; hot file cache; CPU is process-wide.
Compact payload 132,102 bytes vs 262,148 (133,126 with one
overflow group), excluding Go object/allocator overhead. Retained
variants issue identical calls and return identical bytes. File
fallback issues 2,048 extra calls per probe lane (16,384 extra
bytes returned), not necessarily more physical reads. The compact
experiment keeps the original array for parity, so this is not a
peak-RSS measurement. Mixed, short timings do not justify adopting
this particular runtime representation as a default. Compare a
simpler packed-width alternative and test direct verified decoding.
