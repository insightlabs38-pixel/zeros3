# F34 frozen hypotheses, arms, scoring rules and held-out selection

Frozen before any scored dev run and before any held-out family was resolved or fetched. Everything measured
before this file was committed is exploratory (profiling, smoke probes, design probes) and is reported as such.
Anything added or changed after this commit is labelled post-freeze in README.md.

Engine pin: research/next 619728c8156c3cf814211c0eee9e356c83e35194. Lab patch at freeze: `patches/f34-lab-at-freeze.patch`
(zeros3.go and the F34 test file; harness files in `code/`). Candidate binary at freeze: lab worktree at the pin plus that
patch, `go test -tags f34lab -c`, go1.27.5 (sha256 prefix recorded per run in each raw file; c3 = 436f6bac5a1b).

## Mechanisms (all off by default, environment switches)

| Arm | Switch | What it does |
|---|---|---|
| A | none (candidate binary, all F34 switches off) | incumbent behaviour |
| P | pin binary | incumbent, pin build (checks the candidate is inert when off) |
| ZS | `ZEROS3_F34_ZIP_SEEK=1` (read) | ZIP DEFLATE entries served by the shared DEFLATE seeker (dfSeek, also gzip's); unit offsets learned by replays and shared through the read cache; a range replays from the nearest known unit to the range end (incumbent: entry start to entry end) |
| ZI | store built with `ZEROS3_F34_ZIP_INDEX=1` (write) | ZIP DEFLATE segments carry the encoder's per-unit bit offsets (segment type 4, a format fence); readers restart at any unit; long parts of an entry are replayed as parallel pieces; whole replays check the index (so the proof establishes it) |
| MEMO | `ZEROS3_F34_SEEK_MEMO=1` (read) | cross-request reconstruction state: predicted dynamic block headers per stream block, and decoded unit tokens as read-cache entries (gzip and ZIP) |
| NEST | `ZEROS3_F34_NESTED_RANGES=1` (read) | ZIP, concat and executable representations used as delta bases are read by range (incumbent: materialized whole) |
| MR | `ZEROS3_MODEL_RANGES=1` (read) | F32's model range port (repMDReadModelRange in repRangeReader and readSeek, M2c gate) |
| U4/U8/U32 | store built with `ZEROS3_F34_UNIT_TARGET=4/8/32` (write) | predictive unit target (KiB) of the gzip and ZIP encoders; no format change |
| XH | store built with `ZEROS3_ARCHIVE_EXPLICIT_HEADERS=1` (write) | existing DF11 opt-in, measured as a comparator |
| C | composed candidate | ZI store (+U8 if H7 passes, +XH if H8 passes) read with ZS, MEMO, NEST, MR |

## Workload

Dev families (F32 dev families plus one new): d-tgz (prettier npm), d-sdist (ruff sdist), d-gotgz (esbuild npm tgz),
d-goelf (esbuild ELF), d-wheel (ruff manylinux wheels: one large DEFLATE entry), d-pywheel (Django py3 wheels: ~2700
small entries; new), d-model (bert-tiny base + 3 finetunes), d-parquet, d-sqlite, ctl-rand. Stores: policy strong
(all), default (d-model, d-parquet, d-pywheel), stages `ogsk` (optimize, online maintenance, snapshot, offline compact).

Read harness `TestF34Read` (code/zeros3_f34read_test.go): classes r1, r4k, r4ka, r64k, r1m, rep (one range 8x), near
(nearby ranges), whole, conc4 (4 concurrent readers); passes cold (fresh store open, `F34_DROP=1` drops the page cache),
warm (same requests again), fresh (warm caches, a different request set). Every read is compared byte for byte with the
original file (independent oracle); maintenance off during reads. Metrics per class and pass: p50/p95/p99/max latency,
process CPU and allocation per op, units and plaintext bytes decoded, physical bytes read (rchar), peak RSS (VmHWM).
Build side (TestF34Lab): stored bytes (file, phys_noplan), optimize CPU (user s), verify -deep.

Run parameters: `F34_MAXOPS=48 F34_MAXSEC=60 F34_SEED=3434 F34_DROP=1 F34_PASSES=cold,warm,fresh`, GOMAXPROCS 4, one run
at a time, no builds or compiles concurrently with scored reads. Each run reads a fresh copy of the store.

## Scoring rules

* Pairing: arms of a family run interleaved, rep r in order A, B1..Bk and rep r+1 in reverse order. R = 3 reps,
  except arms that read ZIP stores without ZS/ZI (incumbent ZIP replay, seconds per read): R = 2 with `F34_MAXSEC=45`.
* Ratio = median over reps of (B p50 / A p50) for the same class and pass (likewise for p99, CPU/op).
* A/A spread S(class, pass) = max over rep pairs of |log(A_r / A_r')|. An effect is claimed only when
  |log ratio| > max(S, log 1.10). The P arm (pin binary) runs once per family as an inertness check: P/A outside
  max(S, log 1.10) on a primary metric is reported as an inertness failure.
* Exactness: any mismatch or read error kills the mechanism (mechanism killed), whatever the timing.
* A hypothesis passes when every listed condition holds on every listed family.

## Hypotheses

* H1 (ZI, d-wheel, d-pywheel): r4k p50 ratio <= 0.05 in cold, warm and fresh passes on d-wheel; r4k cold p50 <= 0.5 on
  d-pywheel; whole p50 <= 0.6 on d-wheel and <= 1.10 on d-pywheel; stored bytes (phys_noplan) <= +1.0% on both;
  optimize CPU <= 1.10x.
* H2 (ZS on incumbent stores, d-wheel): fresh-pass r4k p50 <= 0.05; cold-pass r4k p50 <= 0.5; zero store-byte change
  (same store). Whole within 1.10.
* H3 (MEMO, d-tgz, d-sdist, d-gotgz, d-wheel with ZI): rep warm and cold p50 <= 0.3; near warm p50 <= 0.6;
  fresh r4k p50 <= 1.10 (no regression) and peak RSS <= 1.25x; whole cold <= 1.10.
* H4 (NEST with ZI, d-wheel): cold-pass mean r4k latency <= 0.2 of ZI without NEST; warm/fresh p50 within 1.10.
* H5 (MR, d-model default and strong): r4k p50 <= 0.1 in all passes; whole p50 <= 1.10.
* H6 inertness (A vs P on every dev family): no primary-metric difference beyond max(S, log 1.10).
* H7 (U8 vs 16 KiB default, d-tgz, d-sdist, read with MEMO off): fresh r4k p50 <= 0.85; stored bytes <= +2%; whole
  CPU/op <= 1.15; optimize CPU <= 1.20. U4 and U32 are descriptive (curve), not adoption candidates.
* H8 (XH comparator, d-tgz, d-sdist): fresh r4k p50 <= 0.6 and stored bytes <= +1.5%; if it passes, C uses it.
* Controls (ctl-rand, d-sqlite, d-parquet, d-goelf): C within max(S, log 1.10) of A on p50 for all classes/passes.

The composition of C is decided only by the H7/H8 outcomes above; no other dev result may change C.

## Held-out selection (resolved and fetched only after this file is committed)

Rule: the 4 newest stable (all-numeric) versions published before 2026-12-01T00:00:00Z (`code/fetch34.py`):

* h-tgz: npm `typescript` tarballs. h-sdist: PyPI `black` sdists. h-gotgz: npm `@biomejs/cli-linux-x64` tarballs.
* h-wheel: PyPI `maturin` manylinux x86_64 wheels (large native entry). h-pywheel: PyPI `setuptools` py3 wheels.
* Controls: h-parquet (squad rows, gzip pages, seed 3401), h-sqlite (gsm8k rows, seed 3402) via `code/gen34.py`
  (sources shared with F32's c-families, so controls only); h-rand: 3 x 4 MiB random, seed 3435.
* No held-out model family: MR is F32's mechanism, already held-out confirmed by F32 (c-model); F34 states this as a
  thin spot.

Held-out procedure: stores built with A (pin binary, strong; default for h-parquet) and with C's build switches (final
candidate binary); reads A vs C, R = 2 interleaved, same run parameters. Confirmation: every dev-passed hypothesis that
applies to a family holds in direction with its ratio threshold relaxed by 1.5x (e.g. 0.05 -> 0.075, 0.6 -> 0.9), exact
reads, verify -deep clean; controls within max(S, log 1.10). A held-out failure is reported, not tuned away.

## Correctness and robustness (tests in zeros3_f34_test.go and existing suites)

Exactness at unit starts, segment boundaries, random and concurrent ranges, whole; learned offsets that disagree with
the replay fail the range; a forged stored index fails the whole replay (proof) and every range crossing the forged
entry; truncated/overlong index refused; damaged table fuzz (existing B8 fuzz); old binaries refuse type-4 segments
(format fence, measured by opening a ZI store with the pin binary); existing seek, ZIP and DF10 tests with switches on
and off; race detector on the F34 tests; focused regression of affected paths for the final candidate.
