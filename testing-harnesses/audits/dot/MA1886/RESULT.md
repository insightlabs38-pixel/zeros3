# MA1886: Direct parity capture halves logical reads, not Linux-accounted physical reads

Qualified MA1880 vs MA1882's direct stream, on a deterministic Go 1.27
net/http tar (SHA-256
`42eecdc9e366f7445d9c424d6ee785a50f10d87b702264da1239b253fa7bf355`).
The second run balanced arm order independently in warm and file-specific
DONTNEED conditions. All 32 complete parity sidecar and restored pack
digests matched, including a footer crossing a 1 MiB member.

| Pack + state | Process logical read MB | Linux-accounted read MB | Generation wall ms |
|---|---:|---:|---:|
| 96 MiB + 199 B, warm | 201.35→100.70 | 0→0 | 291→383 |
| 96 MiB + 199 B, DONTNEED | 201.35→100.70 | 100.67→100.67 | 332→278 |
| 1 MiB + 17 B, warm | 2.10→1.05 | 0→0 | 5.83→5.40 |
| 1 MiB + 17 B, DONTNEED | 2.10→1.05 | 1.05→1.05 | 6.45→6.26 |

Medians of four pairs; the 96 MiB warm candidate ranged 263–529 ms.
The initial MA1884 three-pair pilot tied cache state to variant order
and showed the opposite wall direction at 96 MiB; use it only as
additional evidence of stable byte counts. The storage stack read the
file from cache the second time in these tests. The direct arm saved
about 1 MB of allocated memory but did not reliably speed generation.
Do not ship the more complex pipeline on these results.
