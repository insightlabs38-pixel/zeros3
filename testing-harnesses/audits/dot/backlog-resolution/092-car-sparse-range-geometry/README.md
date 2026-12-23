# MA30-03: parse-time sparse CAR range geometry for cached native readers

**Accepted independent native patch; no cumulative work.** Exact DF135 owner `6a8f18084021014b79f5b379c56c77554baa746e`, pristine engine blob `09f279f0e8ef237400e423185b922abaf96ff9e2`.

The native CAR parser already builds exact immutable section descriptors from verified recipe/table bytes. Its range reader walked all preceding sections for each seek; CARv2 header construction additionally recomputed the entire payload length. For read-cache-eligible parsed tables with at least 1,024 references, record the exact CARv1-relative position every 128 sections while parsing, and retain the terminal payload length. A full binary search routes to the preceding checkpoint; at most 127 extra section positions are skipped within the chosen group, with the original range code serving intersecting components. The wrapper offset remains separately accounted for; original header, derived/exact index tails, final end check, section verification and component digests are unchanged. This is purely derived memory, no new stored format. Charge eight bytes per checkpoint capacity in the existing derived cache accounting.

Initial unconditionally indexed variant is retained in raw evidence. It accelerated cached ranges but incurred avoidable work on one-off parses, notably noisy V2 cold results. The final patch accepts geometry only when there is a cache and the table including its auxiliary bytes fits the existing per-derived-entry admission budget. Uncached and too-small-cache queries retain the old parsing and range operation. No new store size or read limit is imposed.

## Actual native qualification and measurements

Build valid CAR archives with 128, 8,192 or 32,768 sections whose payloads are authentic fragments of three ZeroS3 source revisions. Repeats model shared archives, with real mixed SHA2-256 canonical CIDs, SHA2-512 exact CIDs and short identity multihashes. Exercise CARv1, CARv2 with derived MultihashIndexSorted index, and the same valid index stored explicitly as an exact recipe. V2 has 31/17 byte before/after padding. The native `buildCAR`, `marshalParts`, serialized representation reader and native `carReadRange` serve actual table chunks and body components physically published in native hot packs, via a small fixture adapter that returns verified CAS bytes. Representation wires exceeding the native pack chunk ceiling are supplied from an immutable verified fixture buffer, explicitly not claimed as packed root objects. Full native reconstructed archive bytes and SHA-256 must be identical. Range endpoints include wrapper, header, checkpoint boundaries, random positions, last section, padding and index tail; random request lengths span 1–4096 bytes.

The final arm-rotated stock/candidate/candidate/stock comparison measures each mode twice per process (cold: 18 samples; cached: roughly 416 samples per case). Native component call counts and fetched logical bytes are **identical** in every paired cohort. No skipped digest checks or hidden data-cache improvement; the change only reduces descriptor routing work. For 8,192 rows the extra charged table is 512 B; for 32,768 it is 2,048 B.

Median process CPU across four observations per case, ms (separate cold/cached runs):

| Sections | Encoding | Cold stock → candidate | Cached stock → candidate |
|---:|---|---:|---:|
| 128 | V1 | 1.49 → 1.65 | 10.16 → 8.40 |
| 128 | V2 derived | 1.18 → 1.23 | 8.82 → 11.30 |
| 128 | V2 exact | 3.14 → 1.70 | 11.16 → 14.45 |
| 8,192 | V1 | 52.90 → 55.13 | 19.37 → 14.78 |
| 8,192 | V2 derived | 74.40 → 70.83 | 32.59 → 13.65 |
| 8,192 | V2 exact | 72.67 → 72.75 | 24.20 → 12.87 |
| 32,768 | V1 | 124.38 → 127.66 | 33.04 → 19.16 |
| 32,768 | V2 derived | 186.29 → 172.11 | 71.21 → 14.91 |
| 32,768 | V2 exact | 177.09 → 167.74 | 76.21 → 15.06 |

The 128-row case uses the exact unchanged geometry and shows normal timing variation rather than a claimed benefit or systematic regression. Large genuinely cached V2 range CPU falls by 77–80%; the V1 late-read speedup remains substantial with no body-byte savings. The final cold path is within normal variance and does not allocate the table.

Separate tiny-cache non-admission confirms ordinary fallback and exact tail results. Eight concurrent readers share the same verified cache with independent native pack handles, and each checks its requested exact bytes including index-tail ranges. Final stock and candidate focused panels and candidate actual outer retire-all pass. The prior standalone DF45 generator was used to regenerate the exact isolated engine identity and source map; standalone compiled producer identity passes. Race check recorded separately.

The focused eight-reader race check on the 8,192-section V2-derived cohort passes. Code-only blob `60d1f11d3e4eecee3de0052945793aed755899a8`; exact owner-specific derived metadata blob `6c7276b740ba64df373eb70b910f81cf7324544f`. Patch SHA-256 `b22fc57beedc517a2853b3435bbc699e2e7a195ec9f0f17a3d66d0598a2b6305`, derived metadata patch SHA-256 `faed6cbc28017287cf746a28b8bc638b1871d2d9e9410d73d845505adb7b5084`. The original eager variant is provided only as a raw experiment. Apply the final code patch independently, and separately regenerate the producer identity/map against the intended source revision.

Reproduce with pinned Go 1.27.0/owner engine, test files in code, and `ZEROS3_CAR92_ROOT` pointing at the corpus containing `wholetrace47/corpus/*.go.txt` (the first three sorted source revisions; raw SHA-256 list).

```sh
go test -c -o /tmp/car92.test zeros3.go zeros3_backlog_car92_test.go zeros3_backlog_identity_test.go
GOMAXPROCS=2 /tmp/car92.test -test.v -test.run '^TestBacklogCAR92$'
ZEROS3_G1_RETIRE_ALL=1 GOMAXPROCS=2 /tmp/car92.test -test.v -test.run '^TestBacklogCAR92$'
GOMAXPROCS=2 go test -race -run '^TestBacklogCAR92/8192/v2-derived$' zeros3.go zeros3_backlog_car92_test.go
go test -run '^TestDF45ProducerIdentity$' zeros3.go zeros3_backlog_identity_test.go
```

No full combined gate or cumulative patch work was performed.
