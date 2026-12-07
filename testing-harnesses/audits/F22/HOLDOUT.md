# F22 holdout (frozen before any holdout data)

Frozen at the checkpoint that first contains this file. Nothing below may change after
holdout data exists; a deviation is reported, not repaired.

## Claim under test

P1 (presized active segments: fallocate to the roll target at segment creation, fdatasync
as the segment barrier, zero tail cut at seal and clean close, zero tail cut by recovery)
reduces block-layer bytes written per acknowledged small PUT at one writer, leaves the
barrier count unchanged, costs no latency and loses nothing. Secondary: the out-of-engine
barrier control (code/barrier) is calibrated to the engine on an unseen corpus, so its
one-barrier bounds (BARRIERS.md) can be read as engine-relevant upper bounds.

## Corpus (authentic, local, never used in development)

- Holdout: every regular file under `src/crypto` and `src/net` of the Go 1.27.0
  toolchain module already on the host
  (`/root/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.0.linux-amd64`), smaller than
  1 MiB, sorted by path: 1,698 files, 14,723,764 bytes, median 1,693 bytes.
  List digest (sha256 of the path list): `f1096a5088ef6e10ef738656a4a61447e95b481c038751d58a0a0e98bc58d16e`;
  content digest (sha256 of `sha256sum` over the list): `c6c195beebd591fd9d870e565d04784c1cc4a1b09336af847869e256125406bf`.
- Development (may be used before and after freezing): synthetic rand/text lanes and
  `src/runtime` of the same module (1,203 files, list digest
  `b9ffb919034032aedd954002c3f7a063c7484bc722581b1c629c2e5aa515a77f`).
- Nothing is downloaded; nothing from the corpus is published.

## Arms (one host, one pin, same harness build)

- A: DF48 `3ab035dd`, engine sha256 `2c18b77d…` (`zeros3-df48`).
- B: DF48 + `patches/F22-P1-presized-segments.diff` (`zeros3-f22p`), presize on (default).
- C: binary B with `ZEROS3_SEG_PRESIZE=off` (matched-baseline sanity: same binary, historical path).

## Lanes

- L1: PUT of the 1,698 holdout files, one writer (`-conc 1`), fresh store, uninstrumented,
  drain syncfs charged. L2: same at `-conc 16`.
- Each lane is followed by a separate `iobench get` process over the manifest (process
  restart, files re-read from disk and compared by SHA-256 to the bytes sent).
- Three repetitions, interleaved with rotated order: rep1 A,B,C; rep2 B,C,A; rep3 C,A,B.
- L3 (calibration): `barrier -mode cur` with `-rec` set to the measured A/L1 segment bytes
  per PUT (rounded) and `-frame` 132, 3 reps; and modes `prezero-srf`, `combined-prezero`.

## Metrics (median of three reps)

- bytes/PUT = (block-layer sectors written in the put phase + following drain) x 512 / acked PUTs.
- flushes/PUT, p50 PUT latency (ms), get-pass mismatches.

## Pass rules

- H1: L1 bytes/PUT, B <= 0.90 x A.
- H2: L1 bytes/PUT, C within +-3% of A.
- H3: L2 bytes/PUT, B <= 1.03 x A.
- H4: L1 flushes/PUT, B within +-5% of A (P1 does not claim fewer barriers).
- H5: L1 p50 latency, B <= 1.05 x A.
- H6: zero mismatches and zero errors in every put verification and every get pass.
- H7: L3 `cur` bytes/commit within +-10% of A's L1 bytes/PUT, and per-commit bytes order
  `combined-prezero` < `prezero-srf` < `cur`.

## Decision rule

- H1-H6 pass: P1 is INTEGRATE_CANDIDATE (owner review of the test-model change in
  `patches/F22-P1-test-model-p1c.diff` required).
- H1 fails, H2 and H6 pass: P1 is HOLD with the measured bound.
- H6 fails: P1 is REJECT.
- H7 decides only whether BARRIERS.md may call the control's bounds engine-calibrated on unseen data.
