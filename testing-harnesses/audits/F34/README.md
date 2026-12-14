# F34: Random-access representations and reconstruction architecture

Engine pin: research/next `619728c8156c3cf814211c0eee9e356c83e35194` (DF92/DF93 integrated, fast PASS, authority PASS).
Branch `audit/f34-random-access-representation`, directory `testing-harnesses/audits/F34` only. Nothing here changes
a default, touches main or research/next, or is merged.

## Verdict

**The dominant cost of a range read was replaying compressed data that the representation could not enter in the
middle, and a restart index for ZIP DEFLATE entries removes it.** At the pin a 4 KiB read inside a wheel's large
DEFLATE entry replays the entry from its first byte: 6-9 s on dev (ruff) and 3-11 s on held-out (maturin). With unit
restart offsets, learned on first touch (ZS, no format change) or stored by the encoder (ZI, format fence), the same
reads take 23-81 ms cold with a stored index (53 ms dev, 230 ms held-out when learned), 10-34 ms on new
requests and 0.3-0.5 ms on repeats with MEMO, byte-exact, on dev and held-out. ZS is the best
point on the measured frontier: it passed its frozen hypothesis on dev and on held-out (fresh 4 KiB 0.009x, cold
0.021x, whole 0.98-0.99x, same store, zero bytes), at the cost of one replay to the range end the first time an entry
is touched and of learning that does not survive a restart.

Everything else is partial or failed as frozen:

* **ZI (stored index) failed H1** on dev (whole 1.05x vs a 0.6 bar, small-entry wheels 0.72x vs 0.5, optimize CPU
  1.14-1.19x), and the composed candidate's ZIP whole path, which replays long entries as parallel pieces, made held-
  out whole reads **1.6x slower** (CPU 1.7x). A post-freeze switch that replays whole entries serially (the index is
  still checked) restores whole reads to 0.95-1.00x on held-out without losing the range gain: post-hoc evidence,
  not a frozen pass. The stored index buys little over the learned one once an entry has been touched (fresh 4 KiB
  0.007x vs 0.009x); its real gain is the cold first touch (0.006x vs 0.021x on held-out).
* **MEMO (reconstruction-state reuse)** cuts repeated and nearby gzip/ZIP reads to 1-4% of the incumbent on dev and
  held-out, but its frozen memory bar failed on dev (d-sdist peak RSS 1.26x against 1.25x; held-out 1.03-1.17x), and
  on ranges never seen before it gains only 0.76-0.91x (held-out sdist 0.04x is an outlier).
* **Unit size (U8) and explicit archive headers (XH)** trade whole-read CPU or work only for some archive shapes
  (H7, H8 fail). **NEST** (nested range execution) found no nested ZIP/concat/executable base on any read path, so it
  is evidence blocked, not rejected. **MR** (F32's model ranges) reconfirmed 0.005-0.006x on dev; no held-out model
  family. Held-out controls drifted beyond their two-rep noise bound in both directions on sub-millisecond reads
  (as frozen, a failed control check, reported).

**Adoption advice:** take ZS forward as the next production candidate (opt-in, no format change); keep ZI's range
path only with serial whole replays and a reader-first format rollout; reject parallel whole-entry pieces as built;
keep MEMO behind a memory budget of its own before any default. No default was changed.

## Conclusions by direction

| Direction | Mechanism | Conclusion |
|---|---|---|
| 1, 4 restartable streams, ZIP | ZS: learned ZIP unit offsets via the shared seeker | **production partial**: frozen H2 passed on dev and on held-out (arm added post-freeze); cold first touch and process restart still pay one replay |
| 1, 6 read/write co-design | ZI: encoder-stored ZIP seek index (segment type 4) | **economics killed as frozen** (H1); mechanism sound (index proved on every whole replay, forged/truncated index refused, old binaries refuse fail-closed). Range path worth keeping; whole path see next row |
| 1 parallel decoding | ZI whole entries as parallel pieces | **economics killed**: held-out whole 1.6-1.7x, dev CPU 1.4x; post-hoc serial whole path (post-freeze) restores 0.95-1.06x |
| 1 index spacing | unit target 4/8/32 KiB (U4/U8/U32) | **economics killed** for U8 (whole CPU 1.44x); U4/U32 descriptive curve |
| 2 state reuse | MEMO: predicted block headers + decoded unit tokens in the read cache | **production partial**: latency confirmed on held-out; frozen memory bar failed on dev (1.26x vs 1.25x) |
| 2 recorded match hints | not built | **hard research open**; profile-derived optimistic bound below |
| 3 composable execution | NEST: ZIP/concat/exe delta bases read by range | **evidence blocked**: no store in the matrix put such a base on a read path |
| 4 format-aware, models | MR: F32 tensor range port | **production partial** (F32 held-out; F34 dev reconfirmed) |
| 4 format-aware, archives | XH: DF11 explicit archive headers | **economics killed** as a default (shape dependent: 0.28x tgz, 0.86x sdist) |
| 4 Parquet / SQLite / random | existing structured paths | controls: already served directly; no F34 change |
| 5 shared foundations | `dfSeek`: one DEFLATE restart structure for gzip and ZIP | **production partial**: inert with switches off (qualification); used by ZS, ZI and MEMO |

## Method

* **Order.** Claim, pin, profile the incumbent on 11 dev stores, read the literature, build native prototypes in
  `zeros3.go` (all off by default, environment switches), then commit `FROZEN.md` (hypotheses, arms, bars, scoring,
  held-out rule) **before** any scored run and before any held-out family was resolved or fetched: freeze commit
  `404d19bdc`, 2026-12-14 08:25:57Z. Everything measured before it (profiles, smoke and design probes) is exploratory.
* **Oracle.** Every scored read is compared byte for byte with the original file kept outside the store (independent
  of the engine's own proof); any mismatch or read error kills the mechanism, whatever the timing. Builds run
  `verify -deep`. No scored read in this audit mismatched or failed.
* **Read harness** `TestF34Read` (`code/zeros3_f34read_test.go`): classes r1, r4k (4 KiB), r4ka (aligned 4 KiB),
  r64k, r1m, rep (one range 8x), near (nearby ranges), whole, conc4 (four concurrent readers); passes cold (fresh
  open, page cache dropped), warm (same requests again) and fresh (warm caches, different requests). Seed 3434,
  48 ops per class, 60 s cap per class (45 s for incumbent ZIP arms), GOMAXPROCS 4, one run at a time.
* **Pairing and noise.** Arms of a family run interleaved (A, B1..Bk, then reversed); ratio = median over reps of
  B_r/A_r; the A/A spread S is the largest |log| between A reps; an effect is claimed only beyond max(S, log 1.10).
  Inertness: the pin engine with the same harness (P2) against the candidate binary with every switch off (A).
* **Mechanism vs economics.** A mechanism is killed by a wrong byte or a failed proof; economics are killed by a
  frozen bar on latency, CPU, bytes or memory with exact output.
* **Profile first.** pprof on d-tgz warm 4 KiB: the predictor (`repIRwindow.search`) is 52% of CPU, 5.3 units and
  401 KB of plaintext decoded per 4 KiB request; d-wheel 4 KiB at the pin replays the whole ~25 MB entry (6.4 s).

## What the engine does today (code-read at the pin, then measured)

* Read path: `openObjectReader` -> `authOpenServed`; a representation root is served by `repRangeReader` by kind; a delta's
  base is read through `authRepBody.readSeek`, which seeks only gzip/zstd (serial seeker), Parquet/SST (structured
  range), splice, bit-patch and DEFLATE-translate bodies. Every other base kind is materialized whole and kept as
  `obj:<sha>` in the authority cache.
* Predictive DEFLATE codec (repIR, used by gzip kind 6 and ZIP kind 14): content-defined units around 16 KiB; a unit is
  decoded with up to 128 KiB of warm plaintext read from the semantic child; predicted dynamic block headers need every
  token of their block decoded. The encoder always computes each unit's first-token bit offset (`RangeIndexData`).
  Gzip stores it (recipe section `S`, `gzSeek`); ZIP does not.
* ZIP (kind 14): `zipWrite` replays a deflated entry from its first byte to its last and clips, whatever the range
  (F32's "zip members carry no seek units"). d-wheel strong: 4 KiB read p50 6.4 s, whole 6.5 s (one ~25 MB entry).
* Model (kind 8): not dispatched by `repRangeReader` at the pin; F32's `repMDReadModelRange` is research-only.
* Store-level read cache (`repReadCache`, 96 MiB, FIFO, entries above 1/4 of the budget refused).
* Profile (d-tgz strong, warm 4 KiB): `repIRwindow.search` 52% of CPU (predictor); 5.3 units and 401 KB of plaintext
  decoded per 4 KiB request. d-wheel with ZS warm: delta decode (`xdDecodeFrameWith`/`lzrcDecode`) ~50%.

## Mechanisms built (native, in zeros3.go, all off by default; `patches/f34-lab-at-freeze.patch`)

1. **Shared DEFLATE seeker `dfSeek`** (direction 5): gzip's seeker was refactored into one restart structure used by
   gzip and ZIP: per-unit bit offsets, a learned prefix (`known`) published only after a replay that verified it,
   restart at the nearest known unit, verification of every offset it passes, optional header memo.
2. **ZS, learned ZIP offsets** (direction 1, no format change): a ZIP DEFLATE entry is served by `dfSeek`; the first
   read of an entry learns unit offsets up to its range end; later reads restart at the nearest known unit. The
   seeker lives in the read cache (cost charged), so learning survives across requests but not restarts.
3. **ZI, stored ZIP seek index** (direction 1 + 6): ZIP segment type 4 = DEFLATE + uvarint length + delta-varint
   unit offsets (the encoder's existing `RangeIndexData`). Readers restart anywhere; long parts of an entry are
   regenerated as parallel pieces (`repSeekRead`, at most 4 workers, 256 KiB minimum piece); a whole replay checks the
   index, so the store's proof establishes it. Old binaries refuse type 4 (format fence).
4. **MEMO, reconstruction-state reuse** (direction 2): predicted dynamic block headers kept per stream block, and
   decoded unit tokens kept as read-cache entries (key = sha256(stream id, unit)); cached slices are never appended to.
5. **NEST, nested range execution** (direction 3): ZIP, concat and executable representations used as delta bases
   are read by range through `repRangeReader` instead of materialized whole (sparse requests up to 64 MiB).
6. **MR, model ranges** (direction 4): F32's `repMDReadModelRange` dispatched from `repRangeReader` and `readSeek`
   with F32's M2c gate (served ranges of at most 64 MiB and at most half the object).
7. Comparators: unit target 4/8/32 KiB (`ZEROS3_F34_UNIT_TARGET`, restart granularity vs ratio, BGZF-style trade) and
   DF11's explicit archive headers (`ZEROS3_ARCHIVE_EXPLICIT_HEADERS=1`).

## Dev results (scored, frozen rules; `raw/score/*.txt`, raw runs `raw/reads/*.r?.txt`)

Medians over reps of the p50 latency, ms (ratio to A in brackets where the hypothesis asks for it). Every scored read
in every run was byte-exact against the original file; no run failed.

| family | class / pass | A (incumbent) | candidate arms |
|---|---|---|---|
| d-wheel (ruff, one ~25 MB DEFLATE entry) | 4 KiB cold | 9 250 | ZS 53 (0.006), ZI 23 (0.002), C 24 |
| | 4 KiB warm (same requests) | 9 344 | ZS 22, ZI 21, ZI+MEMO 0.29, C 0.28 |
| | 4 KiB fresh (new requests, warm caches) | 6 274 | ZS 11 (0.002), ZI 10 (0.002), C 10 |
| | whole cold | 6 426 | ZS 6 240 (0.97), ZI 6 586 (1.05), C 6 834; whole p99 ZI 1.36-1.43x A |
| d-pywheel (Django, ~2 700 small entries) | 4 KiB cold | 3.37 | ZI 2.40 (0.72), C 2.53 |
| | 4 KiB fresh | 3.73 | ZI 2.67 (0.73), C 2.06 |
| | whole cold | 1 015 | ZI 1 040 (1.06), C 1 109 (1.15) |
| d-tgz (prettier) | 4 KiB cold / fresh | 12.2 / 12.9 | MEMO 11.6 / 9.8 (0.76); U8 9.9 / 9.0 (0.67); XH 6.0 / 3.7 (0.28) |
| | rep warm / near warm | 8.1 / 12.3 | MEMO 0.19 (0.023) / 0.20 (0.016) |
| | whole cold | 252 | MEMO 217 (0.86); U8 419 (1.66, CPU 1.44x); XH 224 (0.87) |
| d-sdist (ruff sdist) | 4 KiB cold / fresh | 7.2 / 5.5 | MEMO 7.4 / 4.5 (0.80); U8 5.5 / 4.4 (0.76); XH 6.2 / 4.8 (0.86) |
| | rep warm | 16.3 | MEMO 0.24 (0.015); XH 5.8 |
| d-gotgz (esbuild tgz) | 4 KiB cold / fresh | 19.7 / 12.4 | MEMO 16.0 (0.82) / 11.3 (0.91) |
| | rep / near warm | 13.2 / 14.0 | MEMO 0.21 / 0.27 |
| d-model default / strong | 4 KiB, all passes | 61-64 | MR 0.31-0.36 (0.005-0.006) |
| | whole cold | 94 | MR 87 / 109 (A/A spread up to 0.69 in log: within noise) |

Stored bytes (phys_noplan, after offline compact) and optimize CPU (one build each; `raw/builds`):

| store | bytes | vs b1 | optimize CPU s | vs b1 |
|---|---|---|---|---|
| d-wheel b1 / ZI | 51 314 688 / 51 331 072 | +0.03% | 188.7 / 224.3 | 1.19x (rchar 9.9 -> 15.3 GB) |
| d-pywheel b1 / ZI | 25 632 768 / 25 661 440 | +0.11% | 127.0 / 130.5 | 1.03x |
| d-tgz b1 / U4 / U8 / U32 / XH | 10.82 / 10.89 / 10.90 / 12.22 / 10.86 MB | +0.6 / +0.7 / +12.9 / +0.3% | 26.5 / 29.2 / 26.7 / 27.5 / 26.9 | |
| d-sdist b1 / U4 / U8 / U32 / XH | 28.69 / 28.89 / 28.82 / 28.57 / 28.69 MB | +0.7 / +0.5 / -0.4 / 0.0% | 34.2 / 38.6 / 35.5 / 32.7 / 32.1 | |

### Hypotheses (as frozen)

* **H1 ZI: fail.** d-wheel 4 KiB p50 0.002x in all three passes (pass), stored bytes +0.03% / +0.11% (pass); but
  d-wheel whole 1.05x (bar 0.6), d-pywheel 4 KiB cold 0.72x (bar 0.5: the incumbent already serves these small
  entries in 3 ms), d-wheel optimize CPU 1.19x on one build (bar 1.10; build A/A repeat below).
* **H2 ZS: pass.** d-wheel fresh 4 KiB 0.002x, cold 0.006x, whole 0.97-1.00x, same store. Cold p99 stays at
  ~9 s (first touches learn the entry from its start).
* **H3 MEMO: latency bars pass on all four families, memory bar fails.** rep 0.015-0.031x, near warm 0.016-0.037x,
  fresh 4 KiB 0.76-0.98x, whole cold 0.83-1.00x. Peak process RSS median ratio: tgz 1.22, gotgz 1.18, d-wheel (vs
  ZI) 1.00, sdist **1.26** (bar 1.25); per-class high-water mark on whole reads 1.32-1.47x on tgz/sdist.
* **H4 NEST: fail (no effect).** d-wheel cold mean 4 KiB 40.3 vs 39.5 ms without NEST (bar 0.2x). Neither arm ever
  materialized a ZIP base whole (max 175 ms), so the structure NEST serves does not occur on this store's read path.
* **H5 MR: pass.** d-model default and strong 4 KiB 0.005-0.006x in every pass; whole within A/A noise.
* **H6 inertness: fails as written, with no consistent direction.** The single P2 (pin) run per family lands outside
  max(S, log 1.10) in 43 of 351 cells, both ways (0.38x to 2.84x); 30 of them are classes under 5 ms. Of the 13
  slower cells, 8 favour the pin and 5 the candidate (largest: d-gotgz 4 KiB cold 1.21x, d-pywheel default whole fresh
  2.84x with A/A spread 0.86). A 3-run P2 series was not run (thin spot). P (the pin binary built at the start)
  lacked the fresh pass in its harness, so the inertness arm was rerun as P2 (pin engine + current harness).
* **H7 U8: fail.** fresh 4 KiB 0.67x / 0.76x and bytes +0.7% / +0.5% pass; whole-read CPU 1.44x (tgz) fails (bar 1.15).
  U4 and U32 (descriptive): smaller units cut range latency further and cost whole reads 1.7-1.9x; 32 KiB units cost
  ranges 1.2-1.6x and changed tgz's chosen forms (+12.9% bytes).
* **H8 XH: fail.** d-tgz fresh 4 KiB 0.28x and +0.3% bytes pass, d-sdist 0.86x fails (bar 0.6). C therefore uses
  neither U8 nor XH.
* **Controls (C vs A):** ctl-rand, d-sqlite, d-parquet default and strong, d-goelf: every class and pass within
  max(S, log 1.10) except d-goelf conc4 cold 1.13x (S 0.05).
* **Composed C on dev:** d-wheel 4 KiB 9.2 s -> 24 ms cold, 0.28 ms warm, 10 ms fresh; d-tgz/sdist/gotgz 0.76-0.91x
  fresh and ~0.02x on repeated or nearby ranges; d-model 0.006x; whole reads 0.83-1.15x (worst d-pywheel 1.15x,
  d-wheel 1.06x).

## Held-out confirmation (families resolved and fetched after the freeze)

Rule (frozen): the 4 newest stable versions published before 2026-12-01 of packages not used in dev, plus three controls.
Families: h-tgz `typescript` 5.9.3, 6.0.2, 6.0.3, 7.0.2 (npm); h-sdist `black` 26.5.0, 26.5.1, 26.10.0, 26.10.1;
h-gotgz `@biomejs/cli-linux-x64` 2.6.6-2.6.9; h-wheel `maturin` 1.14.0, 1.14.1, 1.15.0, 1.16.0 manylinux x86_64
wheels; h-pywheel `setuptools` 84.0.0, 84.1.0, 84.2.0, 84.2.1; controls h-parquet, h-sqlite (`code/gen34.py`) and
h-rand (3 x 4 MiB, seed 3435). A = pin engine (`pin2`) reading a store it built; C = frozen candidate (`c3`) reading a
store built with C's build switch, with ZS, MEMO, NEST and MR on. R = 2 interleaved (A, C, C, A).

**Exactness: every held-out read in every run byte-exact; every held-out store `verify -deep` clean.** Stored bytes:
h-wheel 43 274 240 -> 43 282 432 (+0.02%, the ZIP seek index); every other family identical (ZI only changes ZIP
segments, and the optimizer chose no ZIP representation for the setuptools wheels).

| family | A p50 (ms) | C / A (p50) |
|---|---|---|
| h-wheel (maturin, ~3-11 s per range at the incumbent) | 4 KiB cold 11 220, fresh 3 250 | 4 KiB 0.006 cold, 0.007 fresh, 0.000 warm; 1 MiB 0.08 cold, 0.03 fresh; **whole 1.63 cold, 1.62 warm, 1.62 fresh** (p99 1.64-1.75x, CPU 1.68-1.72x); peak RSS 0.56x |
| h-tgz (typescript) | rep cold 17.0, near warm 15.6, 4 KiB fresh 17.4, whole cold 848 | rep 0.017 / 0.016, near warm 0.010, 4 KiB fresh 0.91, whole cold 0.72; peak RSS 1.17x |
| h-sdist (black) | rep cold 18.8, 4 KiB fresh 14.3, whole cold 152 | rep 0.015, near warm 0.015, 4 KiB fresh 0.038, whole cold 1.09 (within noise); peak RSS 1.16x |
| h-gotgz (biome) | rep cold 16.6, 4 KiB fresh 33.9, whole cold 21 077 | rep 0.012-0.025, near warm 0.021, 4 KiB fresh 0.88, whole 0.97-0.99; peak RSS 1.03x |
| h-pywheel (setuptools; no ZIP representation chosen) | all classes 0.01-5 ms | mixed 0.65-1.52x, mostly inside A/A noise of sub-millisecond reads |
| controls h-rand, h-sqlite, h-parquet | mostly under 1 ms; whole 7-47 ms | 28 of 81 cells outside max(S, log 1.10): 23 faster, 5 slower; slower: h-sqlite conc4 cold 1.67x (0.13 ms), whole cold 1.52x (7.3 ms, fresh 0.70x), h-rand r1 cold 1.37x (0.08 ms), r64k warm 1.12x, h-parquet r1 warm 1.26x (0.12 ms) |

Frozen confirmation rule: every dev-passed hypothesis that applies to a held-out family holds in direction with its
bar relaxed 1.5x, exact reads, clean verify, controls within max(S, log 1.10).

* **H2 (ZS on incumbent stores)** applies to h-wheel. The frozen held-out plan read only A and C, so the ZS-on-the-
  incumbent-store arm needed to apply H2 was added after the freeze (post-freeze, same binary c3 and parameters, run
  after the A/C series, not interleaved with A): fresh 4 KiB p50 0.009x (bar 0.05, relaxed 0.075), cold 4 KiB 0.021x (bar 0.5, relaxed 0.75), whole 0.98-0.99x (bar 1.10, relaxed 1.15), same store and zero byte change, all reads exact. **H2 holds on held-out.**
* **H5 (MR)** applies to no held-out family (no held-out model family, a frozen thin spot).
* **Exactness and verify: pass.**
* **Controls: fail as written.** 28 of 81 control cells fall outside the bound, 23 of them faster; with R = 2 the A/A
  spread is one pair, so the bound is tight on sub-millisecond reads. A is the pin engine here (not the candidate
  binary with switches off), so these cells mix binary-to-binary noise with switch effects; the dev inertness arm
  showed the same scatter. Reported, not tuned away.
* **Composed C on held-out wheel: whole-entry reads 1.6x slower, beyond any noise.** The dev result for whole reads
  (1.05x p50, p99 1.36-1.43x) understated this. On maturin's entries the parallel pieces cost 1.7x CPU and the wall
  clock follows it: the ZI whole path decodes every piece's 128 KiB warm lead-in and allocates 2.1x as much, and the pieces do not overlap enough to hide it (inferred from wall time tracking CPU; the post-hoc arms below confirm that the piece path is the cause). This is an economics failure of ZI's whole path,
  not a mechanism failure (all bytes exact, index checked on every whole replay).

## Post-freeze work (labelled; none of it changes a frozen verdict)

Everything in this section was done or measured after the freeze commit and is evidence, not a frozen pass or fail.

1. **Inertness arm rebuilt (P -> P2).** The pin binary built at the start lacked the fresh pass in its harness, so the
   inertness arm was rerun with `pin2` (pristine pin engine + the current harness, 9022d2a4c0d7). P2 is also held-out A.
2. **Held-out fetch fix.** `code/fetch34.py` skipped maturin wheels whose filename carries both manylinux and musllinux
   tags; the filter was fixed (the selection rule itself is unchanged). Control generation used the venv python
   (pyarrow); the first h-sqlite build failed for a missing manifest and was rebuilt.
3. **Build A/A repeat.** d-wheel b1 and ZI builds were repeated (b1r2, zi1r2) to get a build-CPU spread: b1 188.7 s
   and 239.8 s (1.27x between two identical builds), ZI 1.19x and 1.14x of its paired b1. Optimize CPU differences
   under ~1.3x are therefore not resolvable with two builds; the ZI read work during optimize (rchar 9.9 -> 15.3 GB,
   +54%) is real and comes from whole replays through the piece path.
4. **H2 held-out arm.** ZS reading the incumbent h-wheel store (2 reps, c3, after the A/C series; not interleaved with
   A). Needed to apply the frozen confirmation rule to H2; see Held-out.
5. **Serial whole-entry variant `ZEROS3_F34_ZIP_WHOLE_SERIAL=1`** (binary c4 = c3 + gofmt + this switch). With a stored
   index, a read of a whole entry (lo = 0, hi = entry length) replays serially with the incumbent decoder, which still
   checks every stored unit offset; parallel pieces serve only long partial ranges.
   * Held-out h-wheel (vs A, 2 reps each, run after the A/C series): Z4 (ZI store, read switches off) whole 1.62-1.68x,
     Z4W 0.95-1.00x (p99 0.95-1.03x, CPU 0.95-0.99x); composed C4W whole 0.96-1.01x vs C 1.62-1.63x; every range class
     unchanged (4 KiB 0.002-0.008x). `raw/score/posthoc-h-wheel.txt`.
   * Dev d-wheel (ZI store, Z4 vs Z4W vs C4W interleaved, R = 3): whole p50 0.95-0.99x of Z4, p99 0.72-0.78x, CPU
     0.68-0.71x; range classes within noise except 4 KiB cold 1.16x (S 0.13) and 1-byte fresh 1.20x (S 0.17). `raw/score/posthoc-d-wheel.txt`.
   * Conclusion: parallel pieces are the cause of the whole-read regression; serial whole replays remove it. Whether
     a parallel whole path can ever pay here (Rapidgzip-style two-stage decoding) is hard research open.
6. **Predictor profile, bound for recorded match hints** (d-tgz strong, fresh 4 KiB, c4, `raw/prof/tgz-*-c4.*`): the
   predictor's token search is 73% of CPU with switches off (`repIRpredictor.token` cum 73%, `repIRwindow.search`
   62%) and ~64% with C's switches. Optimistic bound: hints that removed all search would cut fresh gzip range CPU to
   ~0.27x at best. Byte bound: complete hints amount to the DEFLATE token stream, ~2.8 MB per prettier version against
   89 KB of recipe (d-tgz canon: 357 673 recipe bytes for 4 streams), i.e. roughly doubling the 10.8 MB store. Partial
   hints (only where the predictor is slow or wrong) were not built: **hard research open**, ranked below ZIP restarts
   and below XH, which reached 0.28x on prettier for +0.3% bytes by a different route.
7. **gofmt** of zeros3.go and the lab harness (whitespace only).
8. **Race runs.** The first broad race run (all seek suites with C switches) ran 33 min without finishing and was
   stopped (`raw/tests/race.on.killed.txt`); the narrow race runs on the final patch are below.

## Literature and specifications read (exact references)

| Source | What it establishes | Used for |
|---|---|---|
| zlib `examples/zran.c` (zlib 1.2.13 tree, https://git.acem.ece.illinois.edu/lib/zlib-1.2.13/raw/branch/main/examples/zran.c) | access points at DEFLATE block boundaries every `SPAN` (1 MiB in its test driver); each point stores uncompressed offset, compressed offset, bit offset and the 32 KiB window (`WINSIZE 32768U`); restart by `inflatePrime` + `inflateSetDictionary` | index cost model: ~32 KiB per point; ZeroS3 needs no window because the predictor reads its warm plaintext from the semantic child |
| Knespel & Brunst, "Rapidgzip: Parallel Decompression and Seeking in Gzip Files Using Cache Prefetching", HPDC '23, arXiv:2308.08955 (https://arxiv.org/pdf/2308.08955) | seek points (bit offset + 32 KiB window), two-stage decoding with marker symbols, prefetching chunk cache, 4 MiB chunks; 16.3-17.8 GB/s with an index on 128 cores | parallel pieces from restarts (repSeekRead) and learned offsets (ZS) |
| Zstandard seekable format v0.1.0 (https://fuchsia.googlesource.com/third_party/zstd/+/refs/tags/v1.3.7/contrib/seekable_format/zstd_seekable_compression_format.md) | seek table in a skippable frame (magic 0x184D2A5E), per-frame compressed/decompressed sizes and optional XXH64 low 32 bits, 9-byte footer (frame count, descriptor, magic 0x8F92EAB1) | index stored beside the payload and checked; ZI stores the table inside the representation and lets the whole replay prove it |
| Apache Parquet Page Index (https://parquet.apache.org/docs/file-format/pageindex/) | ColumnIndex (per-page min/max) and OffsetIndex (page locations by row) stored near the footer; no cost to readers that do not use it | format-aware access in the splice/structured path (d-parquet control) |
| BGZF (SAM/BAM spec summary, https://en.wikipedia.org/wiki/BGZF) | gzip members of at most 64 KiB with a BC extra field (BSIZE), 28-byte EOF block, `.gzi` / tabix indexes | restartable-at-write comparator: block size trades ratio for restart cost (the U4/U8/U32 curve measures the same trade inside the predictive codec) |
| indexed_gzip 1.10.3 (https://pypi.org/project/indexed_gzip) | zran-style seek points with 32 KiB windows, built on demand while seeking, `export_index` / `index_file`; no write support | learned (on-demand) index vs stored index (ZS vs ZI) |
| PKWARE APPNOTE.TXT 6.3.4 (https://flutter.googlesource.com/third_party/libzip/+/3bd9f9976e4f1492fdc658ebdc5d368a5ddbdd5f/docs/appnote.txt) | 4.3.7 local file header, 4.3.12 central directory header with the relative offset of the local header (4.4.16; ZIP64 extra field when 0xFFFFFFFF); random access is per entry only, nothing inside a deflated entry | why a wheel's single large DEFLATE entry needs its own restart index |
| SQLite database file format (https://sqlite.org/fileformat.html) | fixed-size pages, a power of two in 512..65536, size at header offset 16; reads start at page boundaries | d-sqlite control: page-aligned structure already served directly |
| safetensors README (https://raw.githubusercontent.com/huggingface/safetensors/main/README.md) | 8-byte little-endian header length N, JSON header with dtype, shape and `data_offsets` per tensor, byte buffer fully indexed with no holes | model ranges: a tensor range maps to an exact byte range of the base and the delta (F32's repMDReadModelRange) |

## Prior work crosswalk

| Prior result | Where | What F34 did with it |
|---|---|---|
| gzip predictive codec stores per-unit bit offsets (`S` recipe section) and seeks (`gzSeek`) | DF10 / B8 (engine at pin) | refactored into the shared `dfSeek`; gzip behaviour unchanged with switches off (qualification, inertness arm) |
| "zip members carry no seek units": 6.1 s per 4 KiB on wheels, a 380x mispricing | F32 README, Access section | ZS (learned) and ZI (stored) restart index: 9.2 s -> 10-24 ms |
| F32 idea 3: "Seek units for zip members (reuse the gzip unit index format) and price zip replay honestly" | F32 README, next steps item 3 | built as ZI with the gzip delta-varint format; pricing left out (plan-cache economics is out of F34 scope) |
| F32 M2 + M2c model ranges (0.006x held-out on c-model) | F32 H7 | ported as MR; reconfirmed on dev (0.005-0.006x); no new held-out model family (thin spot) |
| DF11 explicit archive headers (`ZEROS3_ARCHIVE_EXPLICIT_HEADERS`) | DF11 | measured as comparator XH: strong on prettier tgz (0.28x), weak on ruff sdist (0.86x); H8 fails |
| Store read cache (96 MiB, FIFO) | engine | MEMO keeps decoded unit tokens and the ZIP seeker there; its budget bounds MEMO's memory, but RSS still rose 1.18-1.26x |
| F31: no central resource controller; caches size themselves | F31 | MEMO uses the existing cache rather than a new pool; its RSS cost is reported, not governed |
| F33 recovery / backup | F33 | ZI is a format fence: a backup or bundle of a ZI store cannot be restored by a pin binary (measured refusal) |

## Format fence, migration and corruption behaviour

* A pin binary opening the d-wheel ZI store fails the read with `representation: corrupt: zip table segment type`
  (`raw/reads/fence-pin-on-zi1.txt`): no wrong bytes, but no fallback either, because offline compact removed the
  loose original. Rolling back after writing ZI stores therefore needs a rewrite (re-optimize with the switch off) or
  a reader that ignores the index (the units are unchanged, so treating type 4 as type 3 is a small parser change).
* The index is checked three ways: a whole replay compares every unit's first-token bit position with the index
  (so `verify -deep` and the write-time proof establish it), every range checks each offset it passes, and a forged,
  truncated or overlong index is refused (`TestF34ZipSeekIntegrity`). A learned offset that disagrees with a replay
  fails the read (it is never published), and learned offsets are published only after a replay verified them.
* No new silent path: when the index cannot be trusted, the read fails closed; there is no "fall back to whole replay
  on index error" (deliberately, so a damaged index is visible).

## Limitations and thin spots

* One shared 4-vCPU guest; reads ran alone, but builds b2 overlapped the c3 compile, and the held-out fetch overlapped
  phase-2 reads (network downloads, nice 19). Held-out builds overlapped the qualification and race runs, so held-out
  construction CPU is descriptive only.
* H6 rests on one P2 run per family; its flagged cells go both ways and cluster on sub-5 ms classes.
* The "warm" pass repeats identical requests, so it measures cache hits; "fresh" (added before the freeze after the
  first MEMO probe) is the honest warm-cache number and is the one the hypotheses use for MEMO and units.
* NEST was not exercised by any dev store (no ZIP/concat/exe delta base on the read path); its value is unmeasured.
* The held-out ZIP coverage is one family (maturin); the optimizer did not pick ZIP representations for setuptools
  wheels (forms delta + pin only), so h-pywheel tests the controls' path, not ZI.
* No held-out model family (MR is F32's mechanism, held-out confirmed there).
* Optimize-CPU bar for ZI rests on two builds per arm (post-freeze repeat), and two identical builds differed 1.27x.
* Held-out has R = 2 per arm, so its A/A spread is a single pair; post-hoc held-out arms ran after the A/C series and are
  paired with A reps from 30-90 minutes earlier.
* Recorded match hints were bounded from a profile, not built (post-freeze item 6).
* Dev whole-read latencies drifted between sessions (d-wheel ZI whole p50 6.6 s in phase 2, 8.7 s in the post-hoc
  series on the same store); only paired, interleaved ratios are compared.

## Patch status

* `patches/f34-lab-at-freeze.patch`: the lab state at the freeze (zeros3.go, zeros3_codec_test.go, zeros3_f34_test.go).
* `patches/f34-research-final.patch`: the final research patch against the pin: the frozen candidate plus gofmt
  whitespace and the post-freeze `ZEROS3_F34_ZIP_WHOLE_SERIAL` switch (off by default). Tested on a disposable copy of the pin (`code/qualfinal.sh`, `raw/tests/final.*`): applies cleanly, `go vet` clean, gofmt clean; the focused affected-path suites (seek, seekable ranges, ZIP exact and table fuzz, seekable replay, DF10, model, model ranges, nested range execution, range executor, executable, gzip proof checkpoint, F34) pass 22 of 22 with switches off, with C's read switches and with C plus whole-serial (DF10 profile tests skip by design); race detector on the F34 tests, seek-index integrity and ZIP exact: clean with switches on and off. The lab qualification at the freeze state (`raw/tests/qual.*`) also passed 22 of 22 off and on.
* Status: research only. Every mechanism is behind an environment switch that defaults off; with all switches off the
  engine's behaviour is the pin's (qualification, inertness arm). Not proposed for a default change and not merged.
  The ZI writer switch must not be enabled on a store that an older binary may open (format fence).

## Reproducibility

* Toolchain go1.27.5; candidate test binary `go test -tags f34lab -c -buildvcs=false` of the pin plus the patch, with
  the harness files from `code/` (`zeros3_f34lab_test.go` build side, `zeros3_f34read_test.go` read side). Binary
  sha256 prefixes are written into every raw file (`pin2` 9022d2a4c0d7, `c3` 436f6bac5a1b frozen candidate, `c4`
  67b773454b2a = c3 + gofmt + whole-serial switch).
* Corpora: `code/fetch32.py` (dev families, F32 sources plus d-pywheel), `code/fetch34.py` (held-out rule), and
  `code/gen34.py` (parquet/sqlite controls; needs pyarrow). Stores: `code/build1.sh` per store and policy.
* Reads: `code/runplan.sh plans/<plan>` (plan line: output, store, binary, cap, switches); scoring:
  `python3 -I code/score.py <family.policy>` (env `BASE`, `SKIP`, `METRICS`). Raw: `raw/reads/*.rN.txt` (one
  `F34READ` line per class and pass), `raw/builds`, `raw/score`, `raw/tests`, plan logs `raw/reads/plan.*.log`.
* Qualification: `code/qual.sh` (focused suites with switches off and on); race: `code/race.sh`.
