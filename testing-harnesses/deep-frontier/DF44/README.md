# DF44 · Compression architecture and computational frontier

**Verdict: DF44_PARTIAL.** One native mechanism is adopted. Small pack records (<= 4 KiB) are now
coded by a prepared-context DEFLATE encoder, replacing `compress/flate`. On a fresh holdout, maintenance CPU of
small-object stores falls to 0.34x (geomean) and their bytes by 1.35%, with no format change. Two frozen rules
fail as written. Both trace to one cell: H44-units cold allocation, +2.6%, inside the incumbent's own run-to-run spread.
Engine `zeros3.go` `37dd5920…`; DF43 `5f0c4694…`.
[Design](DESIGN.md) · [Method](METHOD.md) · [Frozen rules](FROZEN.md) · [Ledger](LEDGER.md) · [Ideas](IDEAS.md) ·
[Reproduce](REPRODUCE.md)

## Where the cost was (Phase A, DF43 engine; `raw/dev`)
- Small-object maintenance (3,143 files): `encodePreset` 67% of CPU. Stdlib `fillWindow` alone takes 58%: Go 1.27
  re-encodes the 16 KiB DF35 context on every record's `Reset`. This is DF35's 1.6-3.1x maintenance cost.
- Cold rebalance: LZRC's optimal parse is 65-78% of CPU and dictionary trials 26% (g-net). LZRC already primes
  from a generation-stamped snapshot, so it has no re-priming waste (D44-I2/I3).
- Bytes after maintenance (small objects): payload ~57%, pack framing 22% (each record's digest stored twice),
  journal 9-19% (D44-I1/I4).

## Mechanism (DESIGN.md)
`pdContext` is an immutable hash-chain index of a pack's context, built once (`sync.Once`) and shared read-only by
all staging workers. `pdEncoder` is one per worker: context ‖ record window, lazy matching, and one final RFC 1951
block (dynamic, length-limited and complete, or fixed). It serves independent and preset records <= 4 KiB and
`packPriceLen`, so prices stay exact. The output is plain DEFLATE that the engine inflater and `compress/flate` both
decode. Codecs, fences, the DF35 admission rule and cold LZRC records are unchanged.

## Frozen holdout h44 (fresh npm packages + controls; 3 interleaved reps; `raw/h44/rules.txt`)
| rule | result |
|---|---|
| R1 exactness (every object by SHA-256; verify -deep after maintenance and cold) | PASS, 42/42 lanes |
| R2 maintenance CPU, small-object families (geomean <= 0.70, each <= 0.90) | **PASS 0.341**: svg 0.43, ant 0.29, estk 0.35, synth 0.31 |
| R3 allocated bytes after maintenance (each <= 1.005; small aggregate <= 1.0) | PASS: aggregate 0.9865, ant 0.968, worst 1.000 |
| R4 controls (maint CPU <= 1.10; bytes after maint and cold <= 1.005) | **FAIL**: H44-units cold 1.026 (CPU 0.67, maint bytes 0.999) |
| R5 GET / HEAD p50 geomean <= 1.10 | PASS 1.062 / 1.031 |
| R6 cold CPU geomean <= 1.05; bytes after cold <= 1.005 | **FAIL** on the same cell (CPU 0.802 PASS) |
| R7 PUT CPU geomean <= 1.05 | PASS 1.040 |
Examples (median CPU, incumbent -> candidate): H44-ant maintenance 2.69 -> 0.78 s; synth 30k x 768 B 16.8 -> 5.2 s.
Post-holdout (labeled, `raw/posthold`): the incumbent's own H44-units cold allocation takes 3.95-4.19 MB across 7
runs. The candidate falls in the same modes, and over all 7 runs per arm the medians are 4.084 vs 4.059 MB. The miss is the cold
packer's run-to-run layout variance (D44-I7), but the rules stay failed as written.

## Correctness and qualification (final engine `37dd5920…`, test binary `05f2440b…`)
- Final engine = frozen candidate + a `pdSmallRecords` switch (default on) and source-map renumbering
  (`raw/engine-diff-after-holdout.diff`). `fast` run 1 failed three translation fixtures (GF7/DF2). Their blocks
  translate only at stdlib small-record prices: the native coder stores a 121 B raw block in 31 B, not 89 B,
  so the engine now keeps it raw. This is correct, and `TestDF44TranslationAtNativePrices` asserts it.
  The fixtures select the old coder to keep their premise, and the G1 ledger has a rule for the new test.
- `fast` PASS. Root-qualify (strict, full) PASS: 2258 = 2010 pass + 248 policy skip. +6 DF44 tests, none
  removed, no PASS->SKIP; costs and `baseline-normal.tsv` refreshed.
- Authority PASS, both lanes. Hook 1901 pass + 237 skip, native 109 + 11, G1 ledger exit 0 (295 tests, 36
  invariants). One `prior-failure` acknowledgement: `TestB4InFlightPutAcrossPass`, DF41's known hook flake,
  reproduced here at lane load on DF43 15/100 and DF44 10/100 (`raw/flakes`).
- Fuzz `FuzzDF44PreparedDeflate` (both inflaters): 254k + 148k execs. Mutants 6/8 killed; the 2 survivors are
  equivalent, analyzed in `raw/mutants`. Targeted race: `raw/race`.
- Static: gofmt/vet clean, standard library only, `CGO_ENABLED=0 -trimpath` reproducible (`9216c844…`). DF43's
  binary deep-verifies a DF44-maintained store (`raw/oldreader.txt`). 1d9128d..HEAD: all commits by
  insightlabs38-pixel, no trailers.
- No format, fence, journal or policy change, so no process-kill or ENOSPC lanes apply. NOT RUN: full race,
  multi-hour lab, real cloud, remote/offload lane (no remote code changed).

## Audits
Dot `35cfa6fe` (MA123; 842 findings, no CRITICAL) is still held by owner direction; no finding overlaps the changed
functions. Duet `b965e7f6` (F21 closed).

## Why PARTIAL, and next
The principal small-object cost is solved, but R4/R6 fail as written. The cold path's own costs are measured, not
changed: LZRC parse (D44-I2) and dictionary trials (D44-I3). So are pack framing (D44-I1, 22% of small-object
stores) and the journal (D44-I4). The DF32-DF44 consolidation and DF45+ hypotheses are in
[IDEAS.md](IDEAS.md). Successor not launched.
