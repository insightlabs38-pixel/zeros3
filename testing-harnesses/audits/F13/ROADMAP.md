# F13 C: ranked research roadmap

Source pin e8e86c5; rechecked against research/next 57b83ea (DF28 active),
which does not touch LZRC, the remote read index, CDC or remotePageBytes.
Evidence levels: ENGINE = the engine's own encoder and a verbatim decoder copy
on authentic files; MODEL = arithmetic on ENGINE traces with stated prices;
SOURCE = code reading; CONJECTURE = untested. Nothing here authorizes
implementation; DF owners decide.

## Ranked candidates

| Rank | Candidate | Limitation it removes | External technique and provenance | Adaptation in ZeroS3 | Measured or estimated value | Costs | Safety and compatibility | Experiment and falsifier | Path |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | Prefix fetch for LZRC cold blocks | A small cold read fetches and decodes whole 64 KiB blocks (decodeSpan, zeros3.go:9602; readRemoteSpan 38740+) | Seek points with decoder state: SOCI zTOC gzip checkpoints (32 KiB window, gzip_zinfo.h:62), zstd seekable seek table. Neither stores the cheap part ZeroS3 can: the compressed offset the range decoder has consumed when plaintext reaches a 16 KiB mark, from the same start state | Read index v2: per block, 3 B compressed offset per 16 KiB of plaintext; per 16 KiB compressed page of a coded record, SHA-256. Built in buildRemoteReadIndex by decoding each block once (the body is already re-hashed there). Read: fetch pages up to the checkpoint after the read's end, verify page hashes, decode the prefix | ENGINE, CDC records, self dict, 4 KiB reads: pages 28,915 to 25,245 B (-12.7%), exact 11,843 to 8,174 (-31%), decoded 60,590 to 40,002 (-34%); 64 KiB reads -6.7% pages. MODEL: -11% $ per cold read on GCS Standard internet egress, 0 on GET-only pricing | Local stub +~29 KB page hashes and +17 KB offsets per 69 MB logical at 64 KiB blocks (about 0.07% of logical, local disk); index build decodes every block once (~67 MB/s per core here) | Integrity moves from block plaintext SHA-256 to compressed-page SHA-256 plus a deterministic decoder over bytes already proven to hash to the pack id. Remote objects unchanged; v1 stubs keep the whole-block path. Local hot packs need their own page hashes before using it, or keep whole-block verification | Implement behind read index v2 in a DF branch; A/B on a loopback S3 remote with authentic cold packs; corrupt one page and require detection before decode. Falsify if page bytes fall < 8% or p95 latency/CPU of 4 KiB cold reads does not improve | DF29-31 |
| 2 | 128 KiB cold blocks (requires 1) | 64 KiB restart blocks cost ratio (F9-008) | Larger frames as in zstd seekable writers; packBlockMaxLog 17 already admits 128 KiB (zeros3.go:9172) | Cold recode with blockLog 17; no format change | ENGINE: stored -1.69% (CDC records), -2.1% (one record per file); with prefix fetch a 4 KiB read costs -0.9% pages and +0.25% decode vs today. F9-008's real yq recode: -0.9% | Whole-block reads without 1: +23% pages, +69% decode; break-even only below ~98 cold 4 KiB reads per logical GiB-month (GCS Standard internet), ~45 (Nearline internet) | Format-compatible today; old readers decode 128 KiB blocks | Recode the DF23 cold corpus at blockLog 16 vs 17 with 1 in place. Falsify if stored saving < 1% on authentic cold packs | DF29-31 after 1 |
| 3 | Price-aware remote page geometry | 16 KiB page rounding: a 4 KiB cold read moves 2.4x the compressed bytes it needs | Range-request granularity of eStargz/SOCI lazy pull; provider pricing (raw/p2/PRICES.md) | Remote page size per remote class: 4 KiB where bytes are billed, 16-64 KiB where only requests are | MODEL: 4 KiB pages cut page bytes per 4 KiB cold read 28,915 to 16,110 (-44%); with 1, 12,441 (-57%); with 1 and 4 KiB pages, $ per million cold 4 KiB reads 3.63 to 1.79 on GCS Standard internet | 4x cache slots and per-page metadata; raw-record verification blocks of 4 KiB (4x local hashes); more GETs only for scattered reads | Page size is part of the cache key (zeros3.go:37858); a change needs a cache rebuild, not a format change | Replay a mixed sequential/random cold trace at 4/16/64 KiB pages against a counting S3 endpoint. Falsify if billed bytes fall < 15% or GETs rise > 10% | DF29-31 parameter study |
| 4 | Equal-contract competitive re-baseline | C19 figures overstate restic by its empty repository, compare against MinIO with compression off, and use fixtures below the backup tools' chunk sizes; all predate DF21-DF28 | C1/C19 adapters | Marginal bytes over empty repositories, MinIO compression on, fixtures >= 8x chunk size, current source | SOURCE and receipts: restic 1,384 KiB in C19 is 328 KiB marginal vs ZeroS3 integrated ~280 KiB | One local run of existing scripts | None (measurement only) | Rerun c19 snapshot_controls and general_s3 with the rules in CONTRACTS.md. No falsifier: it corrects a claim | Before any release positioning |
| 5 | Size-class chunking for large unique objects | Every object uses 64 KiB CDC | restic/Borg/Kopia 0.5-8 MiB chunks | Second CDC class for objects whose first pass finds no reuse | SOURCE: the locator already costs 58.5 B per row on disk, 0.05% of 126 KiB chunks (DF21 README), so storage gain is < 0.05%. Value would have to come from remote request counts or planner scale (F10-007) | Re-chunking when a later version appears; two chunk identities for one content | Changes dedup identity; needs a format fence | Screen with F10 planner-scale evidence first. Falsify if request or planner savings < 10% on a large-object panel | DF32+ (low) |

## Negative or dominated directions (measured)

- 256 KiB and 1 MiB cold blocks: even with prefix fetch a 4 KiB read costs
  +9% pages and +38% decode at 256 KiB (CDC records, -2.4% stored), and
  3.6x pages at 1 MiB (one record per file, -6.6% stored). Only bulk
  archive tiers that never serve small reads could want them.
- 32 KiB blocks: +2.3% stored for -16% pages; prefix fetch at 64 KiB gets
  -12.7% pages with no storage cost.
- 4 KiB checkpoint grain: -3.7% pages vs 16 KiB grain at 128 KiB blocks for
  4x the offsets; 16 KiB matches the page and is enough.
- Large chunks everywhere (restic/Borg/Kopia style): would give up the
  small-edit reuse that C19's histories depend on, for < 0.05% storage.
- Raw records (the codec-6 1/16 rule missed, e.g. random data): unaffected
  by every candidate here; the synthetic random control stayed raw.

## Not tested, kept for later (CONJECTURE)

- Shared per-record program context (F9-010) and incremental resemblance
  indexing (F10-007, DF28 H2) are owned by their audits/DF28; F13 adds no
  evidence and does not duplicate them.
- Exporting cold packs as zstd seekable frames for third-party readers:
  interop value only; ratio would drop to zstd's.
- Delta-aware prefix fetch for XD frames (F9-003): same checkpoint idea on
  residual programs; untested.
