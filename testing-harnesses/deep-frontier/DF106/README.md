# DF106 · Representation-authoritative bodies and shared reconstruction execution

**Baseline:** research/next b82b981a (DF104_COMPLETE DF105_COMPLETE). Host: 4 vCPU, Go 1.27.0. Families: DF53 dev
(25 files, 235 versions) and held-out holdout (705 versions), served by `AuthorityOptimize` with the serving default.
Lab: `code/zeros3_df106lab_test.go.txt` (tag `df106lab`, copied to the repository root for a run).

## Cost map (raw/census.txt, raw/costmap-*.tsv)
- Selected bodies: XD deltas (depth 1–2) over pins; no windowed or rep bodies at these sizes. Frames: span p50 128 KiB,
  payload p50 0.6–0.9 KiB, max 31 KiB; no uncoded frame of 64 KiB or more.
- 4 KiB delta read, cold: 2–3 base CDC chunks (90 KB) and one frame decode, 260–540 µs. Second sighting (chunks warm,
  program not yet admitted): 105–310 µs, nearly all frame decode. Third: 20–40 µs from the compiled program cache.
- Decode profile (warm chunks, program cache purged): `xdDecodeFrameWith` appending 80-byte ops 32%, inflate 30%,
  base reads of nested deltas 25%.
- The DF103 lead (33% `readPiece`/`casRead`, 18% SHA-256 under retire-all) comes from the G1 hook's own encoding:
  `xdEncode(..., 0)` writes uncoded literal frames of up to 4 MiB, and every ranged request decoded the whole frame
  (one subtest: 3355 decodes, 6.3 GB of payload read and hashed). Production framing makes the same kind of frame
  for incompressible content that only an older version holds (insert removed later): a 1 MiB literal frame.

## Retained
1. **Frame operations sized once.** `xdCountOps` counts a frame's ops before decoding them, so the decoder
   allocates once at the exact size. Output is identical; decoded frames also hold no slack (`xdFrameBytes`).
   - dev, 4 KiB reads with warm chunks and the program cache purged: 143.7 → 115.6 µs median, −20% (raw/ab-countops.txt).
   - holdout cost map, second sighting: −20 to −28% (d1 4 KiB 105 → 80 µs, d2 312 → 237 µs).
2. **Ranged reads execute long uncoded frames in place (`execRaw`).** Applies to reads of at most 1 MiB (the existing
   `c.sparse` span-read limit) that touch a mode-0 frame of at least 64 KiB not already decoded by the request.
   - The walk reads op headers where they are and copies literal bytes from the envelope straight into the output,
     only the bytes asked for. Runs of copies go to `exec`. A cursor resumes sequential reads within a frame.
   - No per-frame allocation, and such frames never enter the program cache (their bytes stay in the chunk cache).
   - Removed-insert lab (authentic text, 1 MiB random block, edit every 2 KiB; the planner selects a delta with a
     1.18 MiB uncoded frame), 4 KiB reads in the block: cold 1849 → 159 µs, second 2055 → 31 µs,
     third 57 → 31 µs. Piece bytes per cold read: 1.05 MB → 74 KB. Whole reads take the same path as before
     (raw/ab-rawframes-insert.txt).
   - Retire-all `TestP2_RangeReadsMatchReferenceOnEveryLayout`: 115 → 40 s (raw/p2-retire-all.txt).
   - Planner selections on dev and holdout are identical to the baseline (raw/selections.txt).

## Integrity contract (what a ranged read verifies)
- Every byte still comes from whole, SHA-256-verified pieces of the record. Literal bytes never cross a piece
  boundary unverified, and no subrange authenticates a piece.
- Each walked operation is checked exactly as `xdDecodeFrameWith` checks it: tag, lengths, base index and bounds,
  and the frame span. An operation ending at the frame's last byte must end the program.
- Operations after the last one a read needs are not walked. This is the same contract windowed ranged reads
  already have: execute over authenticated inputs, with no whole-frame or object digest (dot MA45-001).
- Only served reads of at most 1 MiB (`authOpenServedFor`) set `sparse`. Proofs and their read probes, deep verify,
  pricing, planning and whole reads never set it, so they still decode and validate whole frames, and whole reads
  still check the object digest.
- Nothing is shared across requests beyond the existing chunk cache. A malformed program can only be published
  unproven: `authProve` decodes every frame.

## Interfaces and compatibility (for DF107)
- `authBody`, `authCtx`, `pieceSeq`, the caches, the record and envelope formats are unchanged. The new parts are
  private to `authDeltaBody` (`execRaw`, `blobFull`, a cursor and scratch) plus `xdCountOps`.
- `rgProducerSums` 'O'/'P' and `rgProducerSource` changed because their source digests changed. Persisted plan caches
  rebuild once; selections are unchanged. The source map was shifted with `code/tocshift.py`.
- DF107's gzip/ZIP/Zstd paths (`authRepBody`, `repRangeReader`) are untouched.

## Measured boundaries (not changed)
- **Read model.** It charges a touched frame unit all of its payload pieces, so it now overprices sparse reads of
  uncoded frames of 64 KiB or more. That is conservative, and none of the 1052 authentic dev/holdout frames
  qualify, so no selection changes. Exact pricing would need non-contiguous units, which is a plan-cache format
  change.
- **Encoder literal split.** Splitting literals at the 128 KiB frame span bounds frames, but it cost +2.1% on a
  deflated 1 MiB text insert. Not Pareto: `execRaw` covers the uncoded case without a format change.
- **Negative authority lookup.** 2.4–3.4 µs (3 syscalls) of a 5.4 µs in-process 4 KiB CDC GET
  (raw/negative-lookup.txt). New records are still published as loose files, possibly by another process, and there
  is no cross-process publication generation to scope a negative result. Not cached (IDEAS).
- The remaining decode cost is inflate (`infFast`) of coded frame programs: codec-specific, not a shared-execution
  problem.

## Qualification and handoff (raw/qualification.txt)
- Candidate 52f2bf7d on baseline b82b981a: `validate.sh fast` PASS and `validate.sh authority` PASS (strict, both
  lanes), once each. Focused: TestDF106*, P2 (native and retire-all), DF16/DF25/DF29/DF42/DF81, TestAuthority*,
  XDelta/Auth fuzz seeds.
- No textual conflict with research/df107 at 6819a5fb. After merging, regenerate the Source map
  (`python3 -I testing-harnesses/deep-frontier/DF106/code/tocshift.py b82b981af`) and `rgProducerSums`
  (`ZEROS3_PRODUCER_UPDATE=1 go test -run '^TestDF45ProducerIdentity$' .`).

