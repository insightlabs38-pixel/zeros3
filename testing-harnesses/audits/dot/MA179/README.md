# MA179: adaptive native page write overlap
**Qualified preview; not in the preferred patch chain.** Three new file writes run serially. If all three take at least 250 μs, later new-page writes may overlap in four-job batches. Each file still uses the original temp-write, file sync, and rename. Batches are joined before the page-directory sync, and only then can the index publish. Existing page bytes are compared exactly. Two optional parallel batch credits are process-wide; without one, a request writes its batch serially. At most eight jobs hold overlap credits (up to six additional writes over two serial writers); ordinary concurrent serial publishers are not capped. The request owns at most four pending encoded page bodies.

| Native publication | ext4 ms before → after | tmpfs ms before → after |
|---|---:|---:|
| 512, cold | 12.23 → 8.03 | 1.28 → 1.88 |
| 512, same | 2.54 → 3.18 | 1.06 → 1.31 |
| 8,192, same | 25.63 → 22.98 | 21.31 → 21.23 |
| 8,192, one edit | 26.16 → 25.40 | 20.69 → 20.26 |
| 8,192, dispersed | 75.18 → 50.03 | 18.16 → 21.58 |
| 8,192, cold | 174.74 → 89.92 | 25.64 → 23.68 |

Fourteen native samples per mode and shape, exact fixed page boundaries, alternating independently compiled binary order. Both index and portable SHA matched on all cells. Guard tests cover error ordering, waiting for all jobs, serial fallback when credits are occupied, concurrent same-root publication, and refusing damaged existing pages. Native child processes were killed at the joined-pages and published-index boundaries on ext4; the original snapshot reopened each time and the new one only appeared after the last boundary. These were not power-loss tests.

Keep the patch for re-testing on another disk or a target with known slow page syncs. It is more than a shaped-latency result, but the tmpfs regressions and single virtual ext4 mount are insufficient for a default change. No public switch or format was introduced, and MA178 remains selected.

Receipts: 25 focused native cases, 8 race cases, six native process-death cases, exact patch reapply, standalone build and vet.
