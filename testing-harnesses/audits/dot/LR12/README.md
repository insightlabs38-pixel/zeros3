# LR12: exact replication roster traffic

**Stateless gate not met; a genuinely warm shared roster is promising.** Seven full research PDFs informed the comparison. 990 signed local negotiation requests in the frozen holdout (570 timed); every reconstructed descriptor and native response matched the exact incumbent. Nothing is enabled or applied to the engine. [Sources](SOURCES.md), [frozen gate](lab/FROZEN.md), [reproduce](REPRODUCE.md).

| 1,200 distinct rows, batch cap 1,024 | Stock JSON | Gzip level 1 | Ordered full digests | Warm shared roster |
|---|---:|---:|---:|---:|
| Go | 110,252 B | 46,350 B | 41,023 B | 2,384 B |
| Kubernetes | 110,438 B | 46,307 B | 40,890 B | 6,346 B |
| CPython | 110,757 B | 46,703 B | 41,169 B | 9,156 B |

- Raw carries the same complete SHA-256 values and lengths. It trimmed ~63% versus plain JSON, but only 11.5–12.2% versus gzip at the primary widths, below the frozen 15% target. Sorted prefix encoding lost to raw on every tested family/width. Signed local raw p95 at 1,024 was −22.9%, +1.5% and −17.9%; no WAN claim. Reusing the Gzip writer and testing levels 6 and 9 did not beat level 1 on any holdout at 1,024.
- Warm basis saved 77.8–94.2% versus raw at 1,024. Charging an initial full basis makes the first pass cost more than direct stateless negotiation in all three, but two such passes repay it in bytes. A later, authenticated roster can be reused as the next basis without implying that its chunks exist in CAS. Refreshing the known roster helped Kubernetes and CPython on the additional release.
- A signed request with a stale basis receives HTTP 409, then falls back to a new exact request, unchanged reply. At an illustrative 25 ms RTT and 100 Mbit/s, a speculative warm hint needs about 91–92% availability to break even against raw. Prefer a basis only when the peer already confirmed it, otherwise use stateless. No production basis-availability data.
- A separate stable-path sample also saved 86–94% with warm matching context. Go-to-CPython had no shared rows; the basis format was 3.1% larger than direct raw. Size and timing vary with overlap and batch shape.

Independent clean replay reproduced roster IDs, packet and fallback sizes exactly and repeated the focused race checks.
These are request/control bytes, not savings on blobs or whole replication. The scratch protocol, timed runs, race checks, stronger compression and mismatch controls are retained for reuse.
