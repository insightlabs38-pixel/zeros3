# DF57 · Shared computational foundations and engine hygiene

**Source:** `research/next` f8b0db08 (DF56 close). **Final engine:** `zeros3.go` 79e67522 (sha256 b2c6e8b4…), unchanged through the close.
Native changes are confined to shared request, digest, manifest and I/O primitives. No format, identity, durability or error-text change.

## Changes (zeros3.go)
- **SigV4 verification.** The canonical request is built and hashed in a single stack buffer: URI, query, headers and signed list are each appended into it.
  - HMAC-SHA256 uses stack ipad/opad buffers, falling back to `crypto/hmac` past 448 bytes.
  - The signature hex is decoded and compared in constant time.
  - Header lookups go through a canonical-key scratch buffer, and the date-scope check compares strings with no `time.Format`.
- **Request headers.** `parsePayloadCheck` scans without lowercasing every header. Header keys are written in canonical form (`Etag`, `Content-Md5`). `writeObjectHeaders` fills one backing slice.
- **Manifest reads.** Records that `casReadH`/`loadManifestBytesV` have already SHA-256-verified are no longer re-hashed. Binary manifests project straight into the served index, with no hex/JSON round trip.
  - Binary decode allocates one string for all chunk digests and one for all text fields.
  - LIST reads each key's creation time through the store fd cache and skips materialising chunk rows; validation, including the chunk-list identity hash, is unchanged.
- **Shared I/O.** A new helper, `newSectionReader`/`scanBufSize`, sizes `bufio` buffers to the section with a 4 KiB floor. It replaces fixed 1 MiB/256 KiB buffers in the journal, checkpoint, seal, segment and pack-seed scans.
- **Hygiene.** The duplicate `hexDigitValue` was removed in favour of `hexVal`. `srcmap.py` regained its missing DF56 entry, so the source map is stable again. `rgProducerSource` was regenerated; the producer digests are unchanged.
- **Audit ports.** MA8-001 (binary manifest → served projection) was revalidated and adopted. MA1-002 (chunkPath array) was rejected because it would change `Join` semantics (IDEAS D57-P). Neither audit branch was merged.

## Evidence (raw/ab-final.txt; interleaved, 6 rounds, alternating order, medians)
| benchmark | B/A time | allocs/op |
|---|---|---|
| head (signed) | **0.561** | 79 → 23 |
| get 4 KiB / 256 KiB | **0.618 / 0.591** | 81 → 22 |
| list 1000 keys | **0.605** | 22149 → 11076 |
| open 2000 objects | 0.920 (B/op 5.50 → 4.74 MB) | = |
| put 4 KiB / 256 KiB / 4 MiB | 1.018 / 0.960 / 1.044 (overlapping ranges; fsync-bound) | 233 → 156 |
| get 4 MiB | 1.008 (SHA-256-bound by design) | 172 → 109 |

- **Controls.** The A/A incumbent control varied by up to ±5% (raw/aa-incumbent.txt). The step-1 A/B is in raw/ab-step1.txt.
- **Profiles.** raw/profiles.txt holds the before and after summaries. Pre-change, SigV4 was 44% of HEAD and `manifestCreatedAt` was 54% of LIST.
- **No PMU.** The container exposes no CPU PMU and `perf` is absent, so all figures are wall-clock, B/op and allocs/op (IDEAS D57-E).

## Qualification (final candidate)
- **Generated data and static checks.** `scripts/validate.sh fast` passed: gofmt, vet, toc_check (55 entries), and root tests at most 1 s (raw/fast.txt). `gofmt -l` and `go vet` are clean.
- **Standalone build.** `zeros3.go` (with only a go.mod) built alone with `CGO_ENABLED=0` and the standard library only.
- **Differential tests** (`zeros3_df57_diff_test.go`) against verbatim incumbent copies:
  - SigV4 canonical URI, query, headers and signed list, plus `headerValuesFor`: 20k random cases.
  - HMAC against `crypto/hmac`.
  - Binary manifest decode, rows-only decode, and the served projection, compared both with `newServedManifest` and with the JSON form.
  - 256 corrupt or truncated inputs, whose error text must match the incumbent's.
- **Fuzz.** `FuzzDF57BinaryManifest` ran 9.6M execs and `FuzzDF57SigV4Canonical` ran 7.8M execs, both clean (raw/fuzz.txt).
- **Targeted families.** The final test binary ran SigV4, Presign, Auth, Manifest, List, Head, Checksum, Copy, History, Version, Replicat, Repair, Sync, Bundle, Journal, Seal, Checkpoint, Segment, P1C, Recover, Locator, Pack, Conditional and Producer tests: 927 passed, 33 skipped (env-gated lanes), 0 failed, 9m39s (raw/qual.txt).
- **Race.** `-race` on DF57, SigV4, ListObjects, concurrent authority/reads/namespace/journal and Seal tests: ok, no reports (raw/race.txt).
- **Deferred to DF59.** The full root-qualify and authority lanes: durability and authority paths are unchanged apart from scan buffer sizes.

## Handoffs (IDEAS.md)
LIST creation time in the namespace row and a direct XML writer (D57-L); open-time segment re-hash and journal replay, small-chunk copy/stat and `verifyPackExact` re-read to DF59 (D57-O/C/V); binary chunk refs to the manifest batch (D57-H).

## Reproduce
```
go test -c -o cand.test .   # incumbent: same at f8b0db08 plus zeros3_df57_test.go
testing-harnesses/deep-frontier/DF57/code/ab.sh inc.test cand.test 6 DF57Engine 1s
go test -run 'DF57' -fuzz FuzzDF57BinaryManifest -fuzztime 60s .
```
