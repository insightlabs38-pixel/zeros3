# DF66 · Manifest representation and serialization

**Source:** `research/next` 3089901d (DF64 close); incumbent engine `zeros3.go` 72712a95…. **Candidate:** see STATE.md.
DF66 was recovered by the DF65 integration owner: the DF65+66 routine started a single session, and no DF66 session was scheduled.
Host: 4 vCPU Xeon Firecracker guest, SHA-NI, no CPU PMU; Go 1.27.0. Bench and tests: `zeros3_df66_bench_test.go`.

## Cost map (incumbent; raw/cost-map.txt, raw/codec-summary.txt)
- **Write path:** building and encoding the binary manifest (ZMF2) of a 4 KiB PUT is about 1% of its CPU. `encodeBinaryManifest`
  alone is 0.36%. The rest of `publishManifestJoined` (36%) is the segment group commit and fsync, which this DF does not own.
- **Serving:** GET, HEAD and ranged reads use the served-manifest cache (DF57), so a hit does no manifest decode. A miss decodes
  the binary rows straight into the index, which costs 0.9–4 µs for small manifests.
- **LIST** is where manifest work shows. Each row without a cache entry reads and hashes its manifest record, then decodes the
  whole manifest only to get `CreatedAt`. In a 1000-key LIST v2, `manifestCreatedAt` is 34% of the profile: the record read is
  15% and the decode 11%. The decode materialises every string, the object digest's hex and the metadata.
- **Allocation waste:** the chunk-list identity allocates a hasher for every manifest. The encoder's output buffer was sized for
  the chunk rows only, so a manifest with 4 KB of metadata grew it 4 times and allocated 18.5 KB.

## Changes (canonical bytes and acceptance unchanged)
- **Validate-only decode** (`decodeBinaryManifestCore(…, text=false)`, used by `manifestCreatedAt`) runs every structural,
  ordering, UTF-8, chunk-list-identity and length check, but materialises no text, metadata or reference. Created-at decode:
  tiny 810 → 415 ns, metadata-heavy 4276 → 1379 ns, 5–7 → 0 allocations. LIST/1000: 11,076 → 6,076 allocations and
  2.03 → 1.54 MB per request; wall 5.15 ms vs 5.38/5.81 ms for A/A (raw/engine-ab-summary.txt).
- **Chunk-list identity:** lists of up to 32 rows are hashed from one stack buffer with `sha256.Sum256`, so no allocation.
  `TestDF66ChunkListID` pins it to SHA-256(tag‖rows) on both paths.
- **Encoder:** exact output capacity, and the creation time is appended into stack scratch. Metadata-heavy encode 7.8 → 2.8 µs and
  10 → 1 allocations; tiny encode 615 → 560 ns and 3 → 1 allocations; 16k-chunk encode 1.37 → 1.17 ms.
- **Every decode** saves 2 allocations, from the identity and the metadata scan (raw/codec-summary.txt).

## Equivalence
- The DF57 differential test and fuzzer compare the new mode with the reference decoder: same acceptance, same error text,
  same numeric fields, creation time and rows. The fuzzer ran 60 s, 675k execs.
- `TestDF66EncodeGolden` pins six edge manifests to the incumbent's encoder digests: non-UTC zone, nanoseconds, nil metadata and
  chunks, non-ASCII version.
- No persistent format, feature, wire or error-text change.

## Negative findings and handoffs (IDEAS.md)
ZMF3 compact manifests (D66-Z) are not adopted. They would be a fenced format generation, worth 1–6% of physical bytes on source
families, and their LIST decode win is now available without a format change. Hex chunk references on the write path (D66-H)
cost < 1% of a PUT. Legacy JSON created_at (D66-J), maintenance decode (D66-R) and namespace-resident creation time (D66-L) are
left to their owners.

## Book (perf-book c880e39)
§8.3: the allocation-only changes were confirmed with `-memprofilerate 1`: `sha256.New` was 58% of created-at bytes. §2.6: codec
microbenchmarks alternate with an incumbent build of the same file (3 rounds). The engine A/B has an A/A copy.

## Qualification and reproduction
Focused (raw/qual-focused.txt): manifest, DF57/P2/DF48/DF61/DF66, LIST, copy/version/sync/bundle and authority/equivalence,
497 tests, PASS. Static (raw/static.txt). No ownership or concurrency change, so no race run.
`go test -run '^$' -bench DF66Codec .`; `go test -run '^$' -bench 'DF57Engine/list/1000$' -benchtime 300x .`.
