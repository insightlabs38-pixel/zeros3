# MA178: avoid unused portable frame copies during paged publication
**Selected audit patch.** Write the same paged snapshots and preserve their exact portable identity. The existing writer built a second contiguous JSON frame solely to hash it. The paged path now marshals the same JSON, computes CRC32C and SHA-256 over the same ordered header, JSON, and trailer, and only materializes the full frame when the existing format guards select flat fallback. Existing shared page reads use a request-owned buffer, but are still compared byte for byte. New page writes remain serial with the same durable file and directory fences. No data layout, visibility order, or format changes.

| Native warm publication | P2 tmpfs ms / MB before → after | P4 ext4 ms / MB before → after |
|---|---|---|
| 64 rows | 0.180 → 0.167 / 0.084 → 0.068 | 1.37 → 1.55 / 0.086 → 0.071 |
| 512 rows | 1.38 → 1.16 / 0.79 → 0.37 | 3.13 → 3.10 / 0.72 → 0.40 |
| 4,096 rows | 11.78 → 8.84 / 6.85 → 3.87 | 20.88 → 13.45 / 7.55 → 3.84 |
| 16,384 rows | 35.23 → 32.63 / 22.20 → 11.38 | 45.81 → 37.32 / 35.43 → 17.28 |

Three independent paired runs per cell, normal GC, deterministic tree boundaries, real descriptor publication excluding capture. Both complete index bytes and old portable frame SHA agree on all cells. Allocation fell in every control; the time effect is mixed. P4 tmpfs 4,096 rows went 10.20 → 11.83 ms despite much lower allocation, while P2 ext4 64 rows went 1.81 → 1.34 ms, opposite the P4 ext4 tiny result. This is an allocation win, not a universal latency win.

Qualification: 37 native cases and 7 race cases, exact reapply, standalone build and vet. Guards cover flat fallback, empty and escaped entries, concurrent matching-root publication, rejecting changed existing pages without publishing a snapshot, and reopening the results.
