# MA1295: retained-version lookup materializes only the requested row

The lookup used by restore and replica metadata currently resolves
the full persisted history under the store mutex. The test-only
candidate consumes and validates the same row fields, but reifies
only the first matching version. In-memory/frozen overlays keep
their existing behavior. All 160 compare cells had exact outcomes
for oldest/middle/newest/missing, including exact resolved manifests.

| Persisted histories | Stock → projected allocated bytes/call (hit) | Stock → projected median, hit range |
|---|---:|---:|
| 12 versions | 4,160 → 272 | 2.81–3.22 → 1.07–1.33 µs |
| 112 versions | 38,688 → 272 | 28.04–31.42 → 5.54–7.83 µs |

The 112-version miss allocated 38,688 → 32 bytes, median 30.49 →
5.42 µs. Live controls allocated the same 32 bytes and had small
mixed timings. A complete persistent payload is still scanned,
so this is not an indexed or sublinear lookup. This is metadata
resolution, not a signed object-transfer benchmark or an expansion
of public S3 versioned APIs. A clean port should share the validated
wire decoder with pruning and preserve existing restore/replica tests.
