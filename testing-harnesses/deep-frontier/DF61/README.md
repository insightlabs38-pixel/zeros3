# DF61 · Packed CAS record framing

**Source:** `research/next` d2351551 (DF60 close); incumbent engine `zeros3.go` d24a489d…. **Final engine:** `zeros3.go` 8068e977… (Qualification).
Host: 4 vCPU Xeon @2.3 GHz Firecracker guest, Go 1.27.0; no CPU PMU (DF58/59 check, not repeated). Evidence: allocated bytes
(st_blocks), per-term byte accounting, process CPU (rusage), wall time.

## Cost map (incumbent, raw/costmap.txt)
Each small object is two raw records (chunk and manifest). Default PUTs write them to segments, and segments seal in place.
The record header and index entry cost 44 + 52 = 96 B/record, even though DF52 gave new stores 16 B pack headers.
That 16 B header reached only packs that `repack` rewrites. Default online maintenance (`maintainOnline`, default options)
leaves sealed segments untouched: they are all-live raw packs. So in the served state every small object kept 88 B of
record headers permanently (DF52 D52-I2).
| corpus (after PUT) | objects | alloc B | record headers | index | payload |
|---|---|---|---|---|---|
| synth 20k x 1 KiB | 20000 | 32.61 M | 1.76 M (5.4%) | 2.08 M (6.4%) | 26.10 M |
| GOROOT/src/go | 558 | 2.93 M | 48.0 K (1.6%) | 0 (open segment) | 2.78 M |
| /usr/include | 4294 | 45.58 M | 379 K (0.8%) | 448 K (1.0%) | 44.08 M |
| /usr/share/zoneinfo | 454 | 0.91 M | 40.0 K (4.4%) | 0 (open segment) | 0.77 M |

A reader needs a segment record's length and codec to tile the file, and its digest to bind the record to the index.
The full digest is recomputed from the payload anyway: recovery re-hashes every record and every read re-hashes.
So a stored copy proves nothing a hash does not. The 8 B anchor that format 2 keeps is enough to bind a record and to
reject torn or foreign bytes (2^-64).

## Change: format 2 segments (store feature `seghdr2`)
- New stores record `seghdr2` together with `packhdr2`. Their segments carry the format 2 pack header and 16 B record
  headers, and seal into ordinary format 2 packs (index, footer and body identity unchanged).
- `scanSegmentFile` parses either format from the segment's own header. A format 2 record is accepted only if the
  writer's header for its re-hashed payload matches byte for byte (anchor, lengths, codec, reserved byte). The first
  mismatch ends the valid prefix, as before.
- Fence: a DF52–DF60 build knows `packhdr2`, but it would delete a format 2 segment as a "bad header", losing
  acknowledged objects. The new name makes those builds refuse the store unchanged (tested against the DF58 build).
- File name `<seq>.sg2`, locator id `sg2-<seq>`. A build that predates FORMAT features (dfbbc8b9) ignores every fence
  and deleted a format 2 `.seg` as a bad header. The first candidate failed `TestDF40PrefeatureBinaryManifests` and
  `TestAuthorityOldBinary…` this way. That build lists only `.seg`, so it now fails closed (stats/gc refuse) and
  every object still reads exactly afterwards. Its own `.seg` with the same sequence number cannot alias (distinct id).
- Upgrade is explicit only: `repack -pack-format 2` records both fences. Routine maintenance never moves the format.
  A store without `seghdr2` keeps writing format 1 segments, and stores with mixed formats read exactly.
- The legacy copy (`clearNativeJournalMarkers`) drops both fences only if the store has no pack and no active segment.

## Results (alternating A/B with A/A control, raw/ab-cpu.txt; bytes raw/costmap.txt)
| | 20k x 1 KiB (n=16) | GOROOT/src/go (n=8) | /usr/include | zoneinfo |
|---|---|---|---|---|
| allocated bytes after PUT | **0.966** | **0.990** | 0.995 | 0.973 |
| PUT CPU (A/A) | 0.980 (1.031) | 0.929 (1.032) | | |
| open CPU (A/A) | 0.976 (0.915) | 1.058 (1.088) | | |
| GET CPU (A/A) | 0.997 (1.028) | 1.11, 1 ms timer resolution (1.000) | | |
Savings are exactly 28 B x records and persist in the served state. After a full `repack` both engines give the same
bytes (±1 block): maintained packs were already format 2. Framing CPU is not measurable here. SHA-256 of the payload
dominates scan, open and read, and header work is a 16 B copy and one compare per record (IDEAS D61-N2).
The +7% PUT CPU seen on the first (pre-DF60) screen was noise: the 16-sample rerun with A/A gives 0.980.

## Not changed (scope), see IDEAS
- The 52 B index entry is now the largest framing term (D61-I, index batch).
- Manifest records cost ~280 B per small object (D61-M).
- Planner pricing still charges 96 B (D61-P).
- Sealed raw segments are never compressed online (D61-R).
- A narrower format 2 header is dominated by these (D61-N1).

## Audit search
dot `INDEX.md`, `FINDINGS.tsv`, `IDEAS.md` and unit reports searched by function names (`scanSegmentFile`,
`putPackRecordHeader`, `packRecordHeaderOK`, record header). Relevant: I-005 (index row repeats the offset = D61-I,
out of scope) and LR192 (a validated ledger determines every pack byte, design evidence only). No framing patch is pending.

## Book application (perf-book c880e39)
- §8.2 "Packing the data": packing pays when the extra bit work is cheaper than the memory or I/O it saves. Here the
  u24 fields cost a few shifts per record against 28 B of durable I/O, so packing pays.
- §8.2 field reordering: this does not apply to an on-disk byte layout.
- §10.4 "multiple tests, single branch": header validation builds the writer's header and compares it with one memcmp
  instead of branching field by field. The scanner now uses the same pattern for both formats.

## Qualification
Final engine `zeros3.go` 8068e977… (raw/qual-root.txt, race.txt, fuzz.txt, static.txt):
- `validate.sh fast` PASS. Strict root-qualify PASS: 2,134 pass, 253 skip, all fresh. That suite includes the P1C
  segment crash matrix, DF52 format/migration, the DF40 pre-feature and authority old-binary tests, and the DF58
  refusal. Attempt 1 failed only on the stale `rgProducerSource`. Regenerated: producer sums C/O/P/S change because
  their reachable source includes segment code, so those plan-cache kinds miss once.
- `-race` over the P1C, DF52, DF56, DF61 and P3 tests: 0 races in 8 runs. Two runs failed. One was the Go heap fault in
  `TestP3_RepackCrashPointsWithPipelinedStaging` (Q60-1). That fault is pre-existing: 5/8 on the incumbent and 5/8 on
  DF61 at GOGC=5. The other run's output was not kept.
- `FuzzDF61SegmentScan` 120 s (217k execs). gofmt, vet, imports unchanged, standalone linux amd64/arm64, reproducible
  build, source/test maps, commit identity.

## Reproduce
`ZEROS3_DF61_CORPUS=<dir>|synth:<n>:<size> [ZEROS3_DF61_N=6000] [ZEROS3_DF61_MAINT=1] go test -run TestDF61CostMap -v .`
on the incumbent and on this engine (copy `zeros3_df61_bench_test.go` into a worktree at d2351551). Tests:
`TestDF61SegmentFormat2`, `TestDF61MixedSegmentsAndUpgrade` (non-short builds the DF58 binary), `FuzzDF61SegmentScan`.
