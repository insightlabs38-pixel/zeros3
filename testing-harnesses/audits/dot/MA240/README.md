# MA240 complete: isolate packed read handles and raw scratch

**Preview only; do not promote the handle cache on these results.** For one proof request under the existing exclusive Store/reader/writer leases, compare eight FIFO-managed handles, a reusable raw scratch slice, both, and two stock lanes. The directory has already passed the original validator. One provider per request and digest proof precede decode, including with scratch reuse. No shared state, relaxed leases or format changes.

105 interleaved observations per native and race run matched page digests, visits, packed read count and proof. The Git-tree fixture uses authentic paths/blob relations with surrogate sizes; wide also contains a flat root.

| Cohort | Opens stock → FIFO | Held time both vs stock | A/A held time |
|---|---:|---:|---:|
| Git | 138 → 2 | .968× | 1.020× |
| Stable | 378 → 2 | .874× | .957× |
| Wide | 591 → 160 | .911× | 1.023× |

Handle-only on Git was 1.032×, so syscall counts aren't a valid speed claim. Reusable raw scratch explained most of the cumulative allocations by bytes: stable 25.45→23.09 MB and wide 77.68→73.90 MB with both enabled. Optimize actual layouts and check their I/O behavior before choosing a default cache size. No cold-cache or physical-device claims.
